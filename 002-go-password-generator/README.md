# 🔐 Go Password Generator

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)
![Security](https://img.shields.io/badge/Security-Crypto%20Random-red?style=for-the-badge)

A secure password generator using cryptographically secure random number generation.

## ✨ Features

- 🔒 **Cryptographically Secure** - Uses `crypto/rand` for true randomness
- ⚙️ **Customizable** - Control length, complexity, and character sets
- 📊 **Strength Analysis** - Real-time password strength estimation
- 🔢 **Batch Generation** - Generate multiple passwords at once
- 🚫 **Ambiguous Character Exclusion** - Avoid confusing characters like 0/O, 1/l/I

## 🚀 Installation

```bash
go build -o go-password-generator main.go
```

## 📖 Usage

```bash
# Generate a 16-character password (default)
./go-password-generator

# Generate a 32-character password
./go-password-generator -l 32

# Generate 5 passwords
./go-password-generator -n 5

# Simple password (no symbols)
./go-password-generator --simple

# Exclude ambiguous characters
./go-password-generator --no-ambiguous
```

## 🛠️ Options

| Flag | Description |
|------|-------------|
| `-l` | Password length (default: 16) |
| `-n` | Number of passwords (default: 1) |
| `--no-upper` | Exclude uppercase letters |
| `--no-lower` | Exclude lowercase letters |
| `--no-digits` | Exclude digits |
| `--no-symbols` | Exclude symbols |
| `--no-ambiguous` | Exclude ambiguous characters (0O1lI) |
| `--simple` | Letters and digits only |

## 📝 Example Output

```
🔐 Go Password Generator
==================================================
📏 Length: 16 | 🔢 Count: 3
📊 Character Set: 94 characters
💡 Complexity: lowercase, uppercase, digits, symbols
🛡️  Strength: 💪 Strong
--------------------------------------------------

🎲 Generated Passwords:

   1. k#Pm9$Xz@wQ2&nLv
   2. Hf7*Jy!mN3@pRs5^
   3. Tz8&Qw#Kx4$Bn6@M

✅ Passwords generated using cryptographically secure random numbers
```

## 📄 License

MIT License
