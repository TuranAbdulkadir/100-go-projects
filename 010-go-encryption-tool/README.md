# 🔐 Go Encryption Tool

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)
![Security](https://img.shields.io/badge/Encryption-AES--256--GCM-red?style=for-the-badge)

A secure file and text encryption tool using AES-256-GCM with PBKDF2 key derivation.

## ✨ Features

- 🔒 **AES-256-GCM** - Military-grade encryption
- 🔑 **PBKDF2** - Secure key derivation (100,000 iterations)
- 📄 **File Encryption** - Encrypt any file securely
- 💬 **Text Encryption** - Encrypt strings for secure sharing
- 🎲 **Key Generation** - Generate random encryption keys
- ♻️ **Deterministic** - Same password always works

## 🚀 Installation

```bash
go mod tidy
go build -o go-encryption-tool main.go
```

## 📖 Usage

```bash
# Encrypt a file
./go-encryption-tool -e -i secret.txt -p mypassword

# Decrypt a file
./go-encryption-tool -d -i secret.txt.enc -p mypassword

# Encrypt text
./go-encryption-tool -e -text "Hello World" -p mypassword

# Decrypt text
./go-encryption-tool -d -text "base64string..." -p mypassword

# Generate random key
./go-encryption-tool -genkey 32
```

## 🛠️ Options

| Flag | Description |
|------|-------------|
| `-e` | Encrypt mode |
| `-d` | Decrypt mode |
| `-i` | Input file path |
| `-o` | Output file path |
| `-p` | Password (or use GO_ENCRYPT_PASSWORD env var) |
| `-text` | Text to encrypt/decrypt |
| `-genkey` | Generate random key of N bytes |

## 🔐 Security Details

| Component | Specification |
|-----------|---------------|
| Encryption | AES-256-GCM |
| Key Derivation | PBKDF2-SHA256 |
| Iterations | 100,000 |
| Salt Size | 32 bytes |
| Nonce Size | 12 bytes |

## 📝 Example Output

```
🔐 Go Encryption Tool
══════════════════════════════════════════════════
📄 Input:  secret.txt
🔒 Output: secret.txt.enc

   Original Size: 1.5 KiB
   Encrypted Size: 1.6 KiB

✅ File encrypted successfully!
   Algorithm: AES-256-GCM
   Key Derivation: PBKDF2 (100000 iterations)
```

## ⚠️ Important Notes

- **Never share your password**
- **Backup your files before encryption**
- **Lost passwords cannot be recovered**

## 📄 License

MIT License
