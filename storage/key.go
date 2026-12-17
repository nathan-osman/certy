package storage

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
)

const (
	KeyTypeRSA   = "rsa"
	KeyTypeECDSA = "ecdsa"

	KeyCurveP256 = "P-256"
	KeyCurveP384 = "P-384"
	KeyCurveP521 = "P-521"
)

// KeyParams holds parameters for a private key.
type KeyParams struct {
	Type  string
	Bits  int
	Curve string
}

func (k *KeyParams) String() string {
	switch k.Type {
	case KeyTypeRSA:
		return fmt.Sprintf("RSA %d-bit", k.Bits)
	case KeyTypeECDSA:
		return fmt.Sprintf("ECDSA %s", k.Curve)
	default:
		return "unknown"
	}
}

const (
	typePrivateKey = "PRIVATE KEY"
	typePublicKey  = "PUBLIC KEY"

	filenamePrivateKey = "key.pem"
)

var (
	errInvalidCurve   = errors.New("invalid elliptic curve")
	errNotAPrivateKey = errors.New("file is not a PKCS#8 private key")
	errInvalidKeyType = errors.New("file is not an RSA or ECDSA private key")
)

type storageKey struct {
	privateKey crypto.PrivateKey
	params     *KeyParams
}

func (s *storageKey) Public() crypto.PublicKey {
	// Note: all private key types in the standard library implement Public()
	return s.privateKey.(interface{ Public() crypto.PublicKey }).Public()
}

func generateRSAPrivateKey(params *KeyParams) (*storageKey, error) {
	p, err := rsa.GenerateKey(rand.Reader, params.Bits)
	if err != nil {
		return nil, err
	}
	return &storageKey{
		privateKey: p,
		params: &KeyParams{
			Type: KeyTypeRSA,
			Bits: params.Bits,
		},
	}, nil
}

func generateECDSAPrivateKey(params *KeyParams) (*storageKey, error) {
	var c elliptic.Curve
	switch params.Curve {
	case KeyCurveP256:
		c = elliptic.P256()
	case KeyCurveP384:
		c = elliptic.P384()
	case KeyCurveP521:
		c = elliptic.P521()
	default:
		return nil, errInvalidCurve
	}
	p, err := ecdsa.GenerateKey(c, rand.Reader)
	if err != nil {
		return nil, err
	}
	return &storageKey{
		privateKey: p,
		params: &KeyParams{
			Type:  KeyTypeECDSA,
			Curve: c.Params().Name,
		},
	}, nil
}

func generatePrivateKey(filename string, params *KeyParams) (*storageKey, error) {
	var (
		k   *storageKey
		err error
	)
	switch params.Type {
	case KeyTypeRSA:
		k, err = generateRSAPrivateKey(params)
	case KeyTypeECDSA:
		k, err = generateECDSAPrivateKey(params)
	default:
		return nil, errors.New("invalid key type specified")
	}
	b, err := x509.MarshalPKCS8PrivateKey(k.privateKey)
	if err != nil {
		return nil, err
	}
	block := pem.EncodeToMemory(&pem.Block{
		Type:  typePrivateKey,
		Bytes: b,
	})
	f, err := os.OpenFile(filename, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if _, err := f.Write(block); err != nil {
		return nil, err
	}
	return k, nil
}

func loadRSAPrivateKey(k *rsa.PrivateKey) *storageKey {
	return &storageKey{
		privateKey: k,
		params: &KeyParams{
			Type: KeyTypeRSA,
			Bits: k.Size() * 8,
		},
	}
}

func loadECDSAPrivateKey(k *ecdsa.PrivateKey) *storageKey {
	return &storageKey{
		privateKey: k,
		params: &KeyParams{
			Type:  KeyTypeECDSA,
			Curve: k.Curve.Params().Name,
		},
	}
}

func loadPrivateKey(filename string) (*storageKey, error) {
	b, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	block, _ := pem.Decode(b)
	if block == nil || block.Type != typePrivateKey {
		return nil, errNotAPrivateKey
	}
	k, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	switch v := k.(type) {
	case *rsa.PrivateKey:
		return loadRSAPrivateKey(v), nil
	case *ecdsa.PrivateKey:
		return loadECDSAPrivateKey(v), nil
	default:
		return nil, errInvalidKeyType
	}
}
