package runtime

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
)

// ErrSecretNotFound is returned by SecretsStore.Get when the (slug, key)
// pair has no row in the backend. Callers should match with errors.Is.
//
// gn_secrets_get traps the WASM guest with a clean "secret not found"
// reason rather than a generic decrypt failure when it sees this — a
// missing secret is a manifest/config issue the plugin author can fix,
// not a cryptographic anomaly.
var ErrSecretNotFound = errors.New("runtime: secret not found")

// ErrSecretDecrypt is returned when the stored ciphertext fails AEAD
// verification (corruption, wrong KEK, AAD mismatch). Surfaced as a
// trap reason without disclosing whether the failure was KEK-side or
// AAD-side, matching the standard AEAD opacity rule.
var ErrSecretDecrypt = errors.New("runtime: secret decrypt failed")

// dekSize is the byte length of a per-plugin Data Encryption Key. We
// use AES-256, so 32 bytes.
const dekSize = 32

// gcmNonceSize is the standard 96-bit nonce length used by AES-GCM.
// Hardcoded rather than reading from cipher.AEAD because the storage
// schema (plugin_secrets.nonce CHECK length = 12) needs to agree at
// compile time, and AES-GCM standardizes 96-bit nonces — using a
// non-standard size disables half the cipher implementations in the
// wild.
const gcmNonceSize = 12

// SecretsStore is the persistence seam the WASM host calls into to
// retrieve plugin secrets. It is intentionally split from the AEAD
// math (in this same file) so a test can inject a fake store without
// dragging in a Postgres pool.
//
// FetchEncrypted returns the raw ciphertext blob for (slug, key) along
// with the per-row nonce and AAD. The caller (the runtime) then asks
// the SecretsCrypto to decrypt. Returning the parts piecemeal — rather
// than a single decrypted value — keeps the trust boundary tight: the
// store has no access to the DEK, and the cryptography has no access
// to the database.
//
// FetchEncrypted MUST return ErrSecretNotFound (possibly wrapped) when
// the row is absent. Other errors are treated as transport failures
// and surfaced as opaque trap reasons.
type SecretsStore interface {
	FetchEncrypted(ctx context.Context, pluginSlug, key string) (ciphertext, nonce, aad []byte, err error)
}

// SecretsCrypto unwraps a plugin's DEK and decrypts one secret blob
// under it.
//
// The two-step shape — UnwrapDEK then OpenSecret — matches the storage
// model: the DEK lives encrypted-under-KEK on the plugin row, the
// secret blobs live encrypted-under-DEK in plugin_secrets. The runtime
// never holds plaintext DEKs across calls; it unwraps for each request.
//
// Implementations MUST run in constant time with respect to the secret
// value (AEAD verify failure must not branch on plaintext content).
// The reference implementation (newAESGCMCrypto) is golang/x/crypto's
// AES-GCM which already satisfies this; alternative implementations
// (HSM-backed, KMS-backed) are responsible for their own constant-time
// guarantees.
type SecretsCrypto interface {
	// UnwrapDEK decrypts the plugin's wrapped DEK using the host KEK.
	// Returns the 32-byte plaintext DEK or an error. Callers SHOULD
	// zero the returned slice when done.
	UnwrapDEK(ctx context.Context, pluginSlug string) ([]byte, error)

	// OpenSecret AEAD-decrypts ciphertext under dek using nonce and
	// aad, returning the plaintext bytes. The error is ErrSecretDecrypt
	// on any AEAD failure (corruption, wrong DEK, AAD mismatch); other
	// errors are transport failures.
	OpenSecret(dek, ciphertext, nonce, aad []byte) ([]byte, error)
}

// DEKProvider is the seam that supplies the plaintext DEK for a given
// plugin. The reference implementation pulls the wrapped DEK from the
// lifecycle plugin row and decrypts it under the host KEK; tests
// inject a fixed-DEK fake.
//
// Returning a slice (rather than a [32]byte) is deliberate: future
// implementations may pull DEKs of different lengths from an HSM and
// the host-side AEAD code keys off len(dek). We validate length at
// the call site.
type DEKProvider interface {
	WrappedDEK(ctx context.Context, pluginSlug string) ([]byte, error)
}

// SecretsService is the bundled view the host_platform.go ABI layer
// consumes. It carries the store + crypto pair so the gn_secrets_get
// implementation is a single dependency rather than two.
//
// A SecretsService is constructed once at process boot via
// NewSecretsService and passed into the Runtime via WithSecretsService.
// It is safe for concurrent use — both halves of the pair are read-only
// after construction, and the underlying Postgres / KMS clients are
// already concurrent-safe.
type SecretsService struct {
	store  SecretsStore
	crypto SecretsCrypto
}

// NewSecretsService bundles a store and crypto into a single
// dependency. Both arguments are required; nil panics because this is
// boot-time wiring (a nil here is a wiring bug, not a recoverable
// runtime condition).
func NewSecretsService(store SecretsStore, crypto SecretsCrypto) *SecretsService {
	if store == nil {
		panic("runtime: NewSecretsService: store is required")
	}
	if crypto == nil {
		panic("runtime: NewSecretsService: crypto is required")
	}
	return &SecretsService{store: store, crypto: crypto}
}

// Get returns the plaintext bytes for (pluginSlug, key) or an error.
//
// The flow is:
//
//   1. Fetch the encrypted row from the store (ciphertext + nonce +
//      AAD as stored).
//   2. Unwrap the plugin's DEK under the host KEK.
//   3. AEAD-decrypt the ciphertext.
//   4. Cross-check the stored AAD against a host-recomputed AAD
//      (pluginSlug || key). This catches a stored AAD that doesn't
//      match the row's identity — e.g., a row copied from one plugin
//      to another would fail this check even before the AEAD verify.
//
// The returned plaintext slice is owned by the caller; the runtime
// does not retain a copy. Callers writing into WASM linear memory
// SHOULD wipe the slice after copying (memzero) to limit
// post-decrypt lifetime on the host heap — this implementation does
// not enforce that because the immediate consumer (host_platform.go)
// hands the bytes straight to the guest and lets the wazero memory
// pin become the new owner.
func (s *SecretsService) Get(ctx context.Context, pluginSlug, key string) ([]byte, error) {
	if pluginSlug == "" {
		return nil, errors.New("runtime: secrets: pluginSlug is required")
	}
	if key == "" {
		return nil, errors.New("runtime: secrets: key is required")
	}

	ciphertext, nonce, aad, err := s.store.FetchEncrypted(ctx, pluginSlug, key)
	if err != nil {
		// ErrSecretNotFound passes through verbatim; other errors are
		// wrapped so the trap reason includes the operational cause.
		if errors.Is(err, ErrSecretNotFound) {
			return nil, err
		}
		return nil, fmt.Errorf("runtime: secrets: fetch: %w", err)
	}

	// Cross-check stored AAD against recomputed AAD before invoking
	// the cipher. If the stored AAD has been tampered with (or the row
	// belongs to a different plugin/key pair) the AEAD itself would
	// catch it, but doing the byte-equal check first lets us return
	// ErrSecretDecrypt without ever putting ciphertext through the
	// cipher — defense in depth, and a slightly faster failure path
	// for the misuse case.
	expectedAAD := aadFor(pluginSlug, key)
	if !constantTimeEqual(aad, expectedAAD) {
		return nil, ErrSecretDecrypt
	}

	dek, err := s.crypto.UnwrapDEK(ctx, pluginSlug)
	if err != nil {
		return nil, fmt.Errorf("runtime: secrets: unwrap DEK: %w", err)
	}
	defer zero(dek)

	plain, err := s.crypto.OpenSecret(dek, ciphertext, nonce, aad)
	if err != nil {
		return nil, err
	}
	return plain, nil
}

// aadFor produces the canonical AAD for a (pluginSlug, key) row. The
// shape is `pluginSlug || 0x00 || key` so the two pieces can't be
// silently re-spliced (e.g. slug="foo", key="bar" produces a different
// AAD than slug="foob", key="ar"). The null byte separator is fine
// because plugin slugs and key strings are both text-encoded and
// neither contains literal NULs in practice.
func aadFor(pluginSlug, key string) []byte {
	out := make([]byte, 0, len(pluginSlug)+1+len(key))
	out = append(out, pluginSlug...)
	out = append(out, 0)
	out = append(out, key...)
	return out
}

// constantTimeEqual is a non-allocating constant-time byte slice
// comparison. We don't import subtle just for this — and the inline
// helper keeps the cross-package dependency tree minimal.
//
// The point is to avoid leaking AAD content (which is host-derived
// and thus low-value, but still) via timing. The math is the standard
// XOR-and-OR fold.
func constantTimeEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	var v byte
	for i := range a {
		v |= a[i] ^ b[i]
	}
	return v == 0
}

// zero overwrites b with zeros. Used to limit DEK plaintext lifetime
// on the host heap; the runtime calls this in a defer right after
// UnwrapDEK so the DEK is wiped before any return path is taken.
//
// Go does not guarantee this isn't optimised away — a sufficiently
// smart compiler could elide a write-and-discard pattern. In practice
// the loop is opaque to escape analysis because b is a slice and the
// write goes through the slice header; the compiler keeps it. If a
// future toolchain breaks this we'd need to switch to runtime.KeepAlive
// or assembly, but that's a different ticket.
func zero(b []byte) {
	for i := range b {
		b[i] = 0
	}
}

// aesGCMCrypto is the production SecretsCrypto. It composes a
// DEKProvider (which knows how to fetch the wrapped-DEK blob from
// storage) with AES-256-GCM for both KEK unwrap and per-secret open.
//
// The KEK is the application-level secret (issue #114 — a 32-byte
// random value held in env/file/KMS). It never crosses the WASM
// boundary; the WASM-visible payload is only the DEK-encrypted
// secret value.
type aesGCMCrypto struct {
	// kek is the host's Key Encryption Key. Exactly dekSize bytes; the
	// constructor rejects any other length so a misconfigured boot
	// can't silently use a truncated key.
	kek []byte

	// provider supplies the wrapped DEK for a plugin slug. The DEK is
	// stored encrypted-under-KEK, AES-GCM with a fixed per-plugin
	// nonce embedded in the wrapped blob. See aesGCMCrypto.UnwrapDEK
	// for the on-disk layout.
	provider DEKProvider
}

// NewAESGCMCrypto returns a SecretsCrypto backed by AES-256-GCM.
//
// kek MUST be exactly 32 bytes (256-bit). Any other length is a hard
// error because AES-128 would weaken the crypto and any other length
// is not a valid AES key. provider is the seam that fetches the
// wrapped-DEK blob — typically a small wrapper over the lifecycle
// plugin row.
//
// Both arguments are required; nil/empty values return an error
// rather than panicking so a misconfigured boot fails with a clear
// startup error rather than at first secret fetch.
func NewAESGCMCrypto(kek []byte, provider DEKProvider) (SecretsCrypto, error) {
	if len(kek) != dekSize {
		return nil, fmt.Errorf("runtime: NewAESGCMCrypto: KEK must be %d bytes, got %d", dekSize, len(kek))
	}
	if provider == nil {
		return nil, errors.New("runtime: NewAESGCMCrypto: provider is required")
	}
	// Defensive copy so a caller mutating the passed slice after
	// construction can't change the KEK out from under us.
	kekCopy := make([]byte, dekSize)
	copy(kekCopy, kek)
	return &aesGCMCrypto{kek: kekCopy, provider: provider}, nil
}

// UnwrapDEK fetches the wrapped DEK from the provider and AES-GCM
// decrypts it under the KEK.
//
// On-disk layout for the wrapped DEK is:
//
//	[ 12-byte nonce ] [ ciphertext || 16-byte tag ]
//
// The fixed-prefix nonce makes the wrapper self-describing: callers
// don't need to thread a separate nonce field through the plugin row.
// AES-GCM requires (key, nonce) uniqueness; the DEK is generated once
// per plugin at install with a fresh random nonce, so there's no
// nonce reuse risk.
//
// AAD on the wrap is `"plugin-dek:" || pluginSlug` so a stolen
// wrapped-DEK blob can't be replayed under a different plugin's slug
// (it wouldn't match the AAD).
func (c *aesGCMCrypto) UnwrapDEK(ctx context.Context, pluginSlug string) ([]byte, error) {
	wrapped, err := c.provider.WrappedDEK(ctx, pluginSlug)
	if err != nil {
		return nil, fmt.Errorf("runtime: unwrap DEK: %w", err)
	}
	if len(wrapped) < gcmNonceSize+16 {
		// 16 = GCM tag size. Anything shorter than nonce+tag can't be
		// a valid blob — fail fast before we hand garbage to the cipher.
		return nil, ErrSecretDecrypt
	}
	nonce := wrapped[:gcmNonceSize]
	ct := wrapped[gcmNonceSize:]

	block, err := aes.NewCipher(c.kek)
	if err != nil {
		// aes.NewCipher only errors on a bad key length, which the
		// constructor already rejected. Defensive: surface as decrypt
		// failure rather than a more leaky "internal error" because
		// the trap reason will be visible to plugin authors.
		return nil, ErrSecretDecrypt
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, ErrSecretDecrypt
	}
	aad := []byte("plugin-dek:" + pluginSlug)
	dek, err := aead.Open(nil, nonce, ct, aad)
	if err != nil {
		return nil, ErrSecretDecrypt
	}
	if len(dek) != dekSize {
		// A wrong-length DEK means either KEK corruption or a wrap
		// from a different scheme. Refuse rather than guess.
		return nil, ErrSecretDecrypt
	}
	return dek, nil
}

// OpenSecret decrypts one secret blob under the supplied DEK.
//
// ciphertext is the raw GCM ciphertext including the 16-byte tag
// appended (the standard golang/crypto/cipher convention). nonce is
// the 12-byte per-secret nonce. aad is the additional authenticated
// data — for plugin secrets, the canonical aadFor(slug, key) value.
//
// Any AEAD failure is collapsed to ErrSecretDecrypt; callers must
// not branch on which AAD bit failed (defense against side-channel
// inference of ciphertext content).
func (c *aesGCMCrypto) OpenSecret(dek, ciphertext, nonce, aad []byte) ([]byte, error) {
	if len(dek) != dekSize {
		return nil, ErrSecretDecrypt
	}
	if len(nonce) != gcmNonceSize {
		return nil, ErrSecretDecrypt
	}
	block, err := aes.NewCipher(dek)
	if err != nil {
		return nil, ErrSecretDecrypt
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, ErrSecretDecrypt
	}
	plain, err := aead.Open(nil, nonce, ciphertext, aad)
	if err != nil {
		return nil, ErrSecretDecrypt
	}
	return plain, nil
}

// Compile-time guard that aesGCMCrypto satisfies SecretsCrypto.
var _ SecretsCrypto = (*aesGCMCrypto)(nil)

// SealSecret is the host-side helper used by the admin install path
// to write a new plugin_secrets row. It is exported so the operator
// CLI (and any future admin REST) can produce the (ciphertext, nonce,
// aad) tuple under the same scheme the WASM read path uses, without
// reimplementing the AAD layout.
//
// The function generates a fresh random nonce per call. AAD is the
// canonical aadFor(slug, key). Returns the (ciphertext, nonce, aad)
// triple ready to INSERT into plugin_secrets. The dek argument is
// expected to be the plaintext DEK; callers are responsible for
// unwrapping it via the same SecretsCrypto.
func SealSecret(dek []byte, pluginSlug, key string, plaintext []byte) (ciphertext, nonce, aad []byte, err error) {
	if len(dek) != dekSize {
		return nil, nil, nil, fmt.Errorf("runtime: SealSecret: DEK must be %d bytes", dekSize)
	}
	if pluginSlug == "" {
		return nil, nil, nil, errors.New("runtime: SealSecret: pluginSlug is required")
	}
	if key == "" {
		return nil, nil, nil, errors.New("runtime: SealSecret: key is required")
	}

	nonce = make([]byte, gcmNonceSize)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, nil, nil, fmt.Errorf("runtime: SealSecret: nonce: %w", err)
	}
	aad = aadFor(pluginSlug, key)

	block, err := aes.NewCipher(dek)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("runtime: SealSecret: cipher: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("runtime: SealSecret: GCM: %w", err)
	}
	ciphertext = aead.Seal(nil, nonce, plaintext, aad)
	return ciphertext, nonce, aad, nil
}
