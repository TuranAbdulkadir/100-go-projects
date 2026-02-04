package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/crypto/pbkdf2"
)

const (
	SaltSize   = 32
	KeySize    = 32 // AES-256
	NonceSize  = 12 // GCM standard nonce size
	Iterations = 100000
)

// Encryptor handles file encryption/decryption
type Encryptor struct {
	Password string
}

// NewEncryptor creates a new encryptor
func NewEncryptor(password string) *Encryptor {
	return &Encryptor{Password: password}
}

// deriveKey derives an encryption key from password using PBKDF2
func (e *Encryptor) deriveKey(salt []byte) []byte {
	return pbkdf2.Key([]byte(e.Password), salt, Iterations, KeySize, sha256.New)
}

// generateSalt generates a random salt
func generateSalt() ([]byte, error) {
	salt := make([]byte, SaltSize)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	return salt, nil
}

// EncryptFile encrypts a file using AES-256-GCM
func (e *Encryptor) EncryptFile(inputPath, outputPath string) error {
	// Read input file
	plaintext, err := os.ReadFile(inputPath)
	if err != nil {
		return fmt.Errorf("failed to read input file: %w", err)
	}

	// Generate salt
	salt, err := generateSalt()
	if err != nil {
		return fmt.Errorf("failed to generate salt: %w", err)
	}

	// Derive key
	key := e.deriveKey(salt)

	// Create cipher
	block, err := aes.NewCipher(key)
	if err != nil {
		return fmt.Errorf("failed to create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return fmt.Errorf("failed to create GCM: %w", err)
	}

	// Generate nonce
	nonce := make([]byte, NonceSize)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return fmt.Errorf("failed to generate nonce: %w", err)
	}

	// Encrypt
	ciphertext := gcm.Seal(nil, nonce, plaintext, nil)

	// Write output: salt + nonce + ciphertext
	output := make([]byte, 0, SaltSize+NonceSize+len(ciphertext))
	output = append(output, salt...)
	output = append(output, nonce...)
	output = append(output, ciphertext...)

	if err := os.WriteFile(outputPath, output, 0644); err != nil {
		return fmt.Errorf("failed to write output file: %w", err)
	}

	return nil
}

// DecryptFile decrypts a file encrypted with EncryptFile
func (e *Encryptor) DecryptFile(inputPath, outputPath string) error {
	// Read input file
	data, err := os.ReadFile(inputPath)
	if err != nil {
		return fmt.Errorf("failed to read input file: %w", err)
	}

	// Validate minimum length
	minLen := SaltSize + NonceSize + 16 // 16 is minimum GCM tag size
	if len(data) < minLen {
		return fmt.Errorf("invalid encrypted file (too small)")
	}

	// Extract salt, nonce, and ciphertext
	salt := data[:SaltSize]
	nonce := data[SaltSize : SaltSize+NonceSize]
	ciphertext := data[SaltSize+NonceSize:]

	// Derive key
	key := e.deriveKey(salt)

	// Create cipher
	block, err := aes.NewCipher(key)
	if err != nil {
		return fmt.Errorf("failed to create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return fmt.Errorf("failed to create GCM: %w", err)
	}

	// Decrypt
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return fmt.Errorf("decryption failed (wrong password?): %w", err)
	}

	// Write output
	if err := os.WriteFile(outputPath, plaintext, 0644); err != nil {
		return fmt.Errorf("failed to write output file: %w", err)
	}

	return nil
}

// EncryptString encrypts a string and returns base64 encoded result
func (e *Encryptor) EncryptString(plaintext string) (string, error) {
	salt, err := generateSalt()
	if err != nil {
		return "", err
	}

	key := e.deriveKey(salt)

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, NonceSize)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := gcm.Seal(nil, nonce, []byte(plaintext), nil)

	// Combine salt + nonce + ciphertext
	result := make([]byte, 0, SaltSize+NonceSize+len(ciphertext))
	result = append(result, salt...)
	result = append(result, nonce...)
	result = append(result, ciphertext...)

	return base64.StdEncoding.EncodeToString(result), nil
}

// DecryptString decrypts a base64 encoded encrypted string
func (e *Encryptor) DecryptString(encoded string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", fmt.Errorf("invalid base64: %w", err)
	}

	minLen := SaltSize + NonceSize + 16
	if len(data) < minLen {
		return "", fmt.Errorf("invalid encrypted data")
	}

	salt := data[:SaltSize]
	nonce := data[SaltSize : SaltSize+NonceSize]
	ciphertext := data[SaltSize+NonceSize:]

	key := e.deriveKey(salt)

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("decryption failed: %w", err)
	}

	return string(plaintext), nil
}

// GenerateKey generates a random encryption key
func GenerateKey(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(bytes), nil
}

func main() {
	// Command line flags
	encrypt := flag.Bool("e", false, "Encrypt mode")
	decrypt := flag.Bool("d", false, "Decrypt mode")
	input := flag.String("i", "", "Input file")
	output := flag.String("o", "", "Output file")
	password := flag.String("p", "", "Password (or use GO_ENCRYPT_PASSWORD env var)")
	text := flag.String("text", "", "Encrypt/decrypt text instead of file")
	genKey := flag.Int("genkey", 0, "Generate random key of specified length")
	flag.Parse()

	// Generate key mode
	if *genKey > 0 {
		key, err := GenerateKey(*genKey)
		if err != nil {
			fmt.Fprintf(os.Stderr, "❌ Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("🔑 Generated Key (%d bytes):\n%s\n", *genKey, key)
		return
	}

	// Check mode
	if !*encrypt && !*decrypt {
		fmt.Println("🔐 Go Encryption Tool")
		fmt.Println()
		fmt.Println("Usage:")
		fmt.Println("  go-encryption-tool -e -i <input> -o <output> -p <password>")
		fmt.Println("  go-encryption-tool -d -i <input> -o <output> -p <password>")
		fmt.Println("  go-encryption-tool -e -text \"message\" -p <password>")
		fmt.Println("  go-encryption-tool -genkey 32")
		fmt.Println()
		fmt.Println("Options:")
		fmt.Println("  -e            Encrypt mode")
		fmt.Println("  -d            Decrypt mode")
		fmt.Println("  -i string     Input file")
		fmt.Println("  -o string     Output file")
		fmt.Println("  -p string     Password")
		fmt.Println("  -text string  Text to encrypt/decrypt")
		fmt.Println("  -genkey int   Generate random key")
		fmt.Println()
		fmt.Println("Environment:")
		fmt.Println("  GO_ENCRYPT_PASSWORD   Default password")
		fmt.Println()
		fmt.Println("Examples:")
		fmt.Println("  go-encryption-tool -e -i secret.txt -o secret.enc -p mypassword")
		fmt.Println("  go-encryption-tool -d -i secret.enc -o secret.txt -p mypassword")
		fmt.Println("  go-encryption-tool -e -text \"Hello World\" -p mypassword")
		return
	}

	// Get password
	pwd := *password
	if pwd == "" {
		pwd = os.Getenv("GO_ENCRYPT_PASSWORD")
	}
	if pwd == "" {
		fmt.Fprintln(os.Stderr, "❌ Error: Password required (-p or GO_ENCRYPT_PASSWORD)")
		os.Exit(1)
	}

	encryptor := NewEncryptor(pwd)

	// Text mode
	if *text != "" {
		if *encrypt {
			encrypted, err := encryptor.EncryptString(*text)
			if err != nil {
				fmt.Fprintf(os.Stderr, "❌ Error: %v\n", err)
				os.Exit(1)
			}
			fmt.Println("🔒 Encrypted:")
			fmt.Println(encrypted)
		} else {
			decrypted, err := encryptor.DecryptString(*text)
			if err != nil {
				fmt.Fprintf(os.Stderr, "❌ Error: %v\n", err)
				os.Exit(1)
			}
			fmt.Println("🔓 Decrypted:")
			fmt.Println(decrypted)
		}
		return
	}

	// File mode
	if *input == "" {
		fmt.Fprintln(os.Stderr, "❌ Error: Input file required (-i)")
		os.Exit(1)
	}

	// Generate output filename if not provided
	outputPath := *output
	if outputPath == "" {
		if *encrypt {
			outputPath = *input + ".enc"
		} else {
			outputPath = strings.TrimSuffix(*input, ".enc")
			if outputPath == *input {
				outputPath = *input + ".dec"
			}
		}
	}

	fmt.Println("🔐 Go Encryption Tool")
	fmt.Println(strings.Repeat("═", 50))

	if *encrypt {
		fmt.Printf("📄 Input:  %s\n", *input)
		fmt.Printf("🔒 Output: %s\n", outputPath)
		fmt.Println()

		inputInfo, _ := os.Stat(*input)
		if inputInfo != nil {
			fmt.Printf("   Original Size: %s\n", formatBytes(inputInfo.Size()))
		}

		if err := encryptor.EncryptFile(*input, outputPath); err != nil {
			fmt.Fprintf(os.Stderr, "❌ Error: %v\n", err)
			os.Exit(1)
		}

		outputInfo, _ := os.Stat(outputPath)
		if outputInfo != nil {
			fmt.Printf("   Encrypted Size: %s\n", formatBytes(outputInfo.Size()))
		}

		fmt.Println()
		fmt.Println("✅ File encrypted successfully!")
		fmt.Printf("   Algorithm: AES-256-GCM\n")
		fmt.Printf("   Key Derivation: PBKDF2 (%d iterations)\n", Iterations)

	} else {
		fmt.Printf("🔒 Input:  %s\n", *input)
		fmt.Printf("📄 Output: %s\n", outputPath)
		fmt.Println()

		if err := encryptor.DecryptFile(*input, outputPath); err != nil {
			fmt.Fprintf(os.Stderr, "❌ Error: %v\n", err)
			os.Exit(1)
		}

		outputInfo, _ := os.Stat(outputPath)
		if outputInfo != nil {
			fmt.Printf("   Decrypted Size: %s\n", formatBytes(outputInfo.Size()))
		}

		fmt.Println()
		fmt.Println("✅ File decrypted successfully!")
	}
}

func formatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
