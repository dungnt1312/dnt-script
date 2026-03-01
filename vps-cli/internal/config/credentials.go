package config

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

const CredentialsFile = "credentials.yaml"

type DBCredential struct {
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	Database string `yaml:"database,omitempty"`
}

type CredentialsConfig struct {
	Databases map[string]DBCredential `yaml:"databases"`
	key       []byte
}

func LoadCredentials() (*CredentialsConfig, error) {
	path := filepath.Join(ConfigDir, CredentialsFile)

	key, err := getOrCreateKey()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return &CredentialsConfig{
			Databases: make(map[string]DBCredential),
			key:       key,
		}, nil
	}
	if err != nil {
		return nil, err
	}

	var cfg CredentialsConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	cfg.key = key

	for name, cred := range cfg.Databases {
		if decrypted, err := decrypt(key, cred.Password); err == nil {
			cred.Password = decrypted
			cfg.Databases[name] = cred
		}
	}

	return &cfg, nil
}

func (c *CredentialsConfig) Save() error {
	path := filepath.Join(ConfigDir, CredentialsFile)

	encrypted := make(map[string]DBCredential)
	for name, cred := range c.Databases {
		encPass, err := encrypt(c.key, cred.Password)
		if err != nil {
			return err
		}
		encrypted[name] = DBCredential{
			User:     cred.User,
			Password: encPass,
			Database: cred.Database,
		}
	}

	tmp := CredentialsConfig{Databases: encrypted}
	data, err := yaml.Marshal(tmp)
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0600)
}

func (c *CredentialsConfig) AddCredential(dbName, user, password string) {
	c.Databases[dbName] = DBCredential{
		User:     user,
		Password: password,
		Database: dbName,
	}
}

func (c *CredentialsConfig) GetCredential(dbName string) (DBCredential, bool) {
	cred, ok := c.Databases[dbName]
	return cred, ok
}

func (c *CredentialsConfig) RemoveCredential(dbName string) {
	delete(c.Databases, dbName)
}

func getOrCreateKey() ([]byte, error) {
	keyPath := filepath.Join(ConfigDir, ".key")

	if data, err := os.ReadFile(keyPath); err == nil {
		return base64.StdEncoding.DecodeString(string(data))
	}

	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}

	encoded := base64.StdEncoding.EncodeToString(key)
	if err := os.WriteFile(keyPath, []byte(encoded), 0600); err != nil {
		return nil, err
	}

	return key, nil
}

func encrypt(key []byte, plaintext string) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

func decrypt(key []byte, ciphertext string) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	data, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", fmt.Errorf("ciphertext too short")
	}

	nonce, cipherData := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, cipherData, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}
