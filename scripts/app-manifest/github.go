package main

import (
	"bytes"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

type apiCall func(method, path, token string, body, result any) error

// Never expose a transport error: the conversion path contains a single-use code.
func github(method, path, token string, body, result any) error {
	var b bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&b).Encode(body); err != nil {
			return errors.New("invalid request")
		}
	}
	req, err := http.NewRequest(method, "https://api.github.com"+path, &b)
	if err != nil {
		return errors.New("invalid API request")
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	// Disable proxy inheritance and redirects for credential-bearing requests.
	client := http.Client{Transport: &http.Transport{DisableKeepAlives: true}, Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		return errors.New("API request outcome unknown")
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return fmt.Errorf("GitHub HTTP %d", res.StatusCode)
	}
	if result != nil && json.NewDecoder(io.LimitReader(res.Body, 2<<20)).Decode(result) != nil {
		return errors.New("unreadable GitHub response")
	}
	return nil
}

func jwt(id int64, key []byte) (string, error) {
	block, _ := pem.Decode(key)
	bad := errors.New("invalid RSA Document")
	if block == nil {
		return "", bad
	}
	k, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		v, err := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err != nil {
			return "", bad
		}
		var ok bool
		k, ok = v.(*rsa.PrivateKey)
		if !ok {
			return "", bad
		}
	}
	encode := base64.RawURLEncoding.EncodeToString
	now := time.Now().Unix()
	claims := fmt.Sprintf(`{"iat":%d,"exp":%d,"iss":"%d"}`, now-60, now+480, id)
	msg := encode([]byte(`{"alg":"RS256","typ":"JWT"}`)) + "." + encode([]byte(claims))
	digest := sha256.Sum256([]byte(msg))
	sig, err := rsa.SignPKCS1v15(rand.Reader, k, crypto.SHA256, digest[:])
	if err != nil {
		return "", bad
	}
	return msg + "." + encode(sig), nil
}
