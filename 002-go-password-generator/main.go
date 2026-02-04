package main

import (
	"crypto/rand"
	"flag"
	"fmt"
	"math/big"
	"os"
	"strings"
)

// Character sets for password generation
const (
	LowerCase   = "abcdefghijklmnopqrstuvwxyz"
	UpperCase   = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	Digits      = "0123456789"
	Symbols     = "!@#$%^&*()_+-=[]{}|;:,.<>?"
	Ambiguous   = "0O1lI"
)

// PasswordConfig holds the configuration for password generation
type PasswordConfig struct {
	Length          int
	Count           int
	IncludeUpper    bool
	IncludeLower    bool
	IncludeDigits   bool
	IncludeSymbols  bool
	ExcludeAmbiguous bool
}

// PasswordGenerator generates secure random passwords
type PasswordGenerator struct {
	Config  PasswordConfig
	CharSet string
}

// NewPasswordGenerator creates a new password generator
func NewPasswordGenerator(config PasswordConfig) *PasswordGenerator {
	pg := &PasswordGenerator{Config: config}
	pg.buildCharSet()
	return pg
}

// buildCharSet constructs the character set based on configuration
func (pg *PasswordGenerator) buildCharSet() {
	var chars strings.Builder

	if pg.Config.IncludeLower {
		chars.WriteString(LowerCase)
	}
	if pg.Config.IncludeUpper {
		chars.WriteString(UpperCase)
	}
	if pg.Config.IncludeDigits {
		chars.WriteString(Digits)
	}
	if pg.Config.IncludeSymbols {
		chars.WriteString(Symbols)
	}

	charset := chars.String()

	// Remove ambiguous characters if requested
	if pg.Config.ExcludeAmbiguous {
		for _, c := range Ambiguous {
			charset = strings.ReplaceAll(charset, string(c), "")
		}
	}

	pg.CharSet = charset
}

// Generate creates a single secure password
func (pg *PasswordGenerator) Generate() (string, error) {
	if len(pg.CharSet) == 0 {
		return "", fmt.Errorf("no character set available")
	}

	password := make([]byte, pg.Config.Length)
	charSetLen := big.NewInt(int64(len(pg.CharSet)))

	for i := 0; i < pg.Config.Length; i++ {
		randomIndex, err := rand.Int(rand.Reader, charSetLen)
		if err != nil {
			return "", fmt.Errorf("failed to generate random number: %w", err)
		}
		password[i] = pg.CharSet[randomIndex.Int64()]
	}

	return string(password), nil
}

// GenerateMultiple creates multiple passwords
func (pg *PasswordGenerator) GenerateMultiple() ([]string, error) {
	passwords := make([]string, pg.Config.Count)

	for i := 0; i < pg.Config.Count; i++ {
		pwd, err := pg.Generate()
		if err != nil {
			return nil, err
		}
		passwords[i] = pwd
	}

	return passwords, nil
}

// CalculateStrength estimates password strength
func (pg *PasswordGenerator) CalculateStrength() string {
	entropy := float64(pg.Config.Length) * (float64(len(pg.CharSet)) / 4.0)

	switch {
	case entropy < 28:
		return "❌ Very Weak"
	case entropy < 36:
		return "⚠️  Weak"
	case entropy < 60:
		return "✅ Moderate"
	case entropy < 128:
		return "💪 Strong"
	default:
		return "🔒 Very Strong"
	}
}

// GetComplexity returns a description of password complexity
func (pg *PasswordGenerator) GetComplexity() []string {
	var features []string

	if pg.Config.IncludeLower {
		features = append(features, "lowercase")
	}
	if pg.Config.IncludeUpper {
		features = append(features, "uppercase")
	}
	if pg.Config.IncludeDigits {
		features = append(features, "digits")
	}
	if pg.Config.IncludeSymbols {
		features = append(features, "symbols")
	}

	return features
}

func main() {
	// Parse command line flags
	length := flag.Int("l", 16, "Password length")
	count := flag.Int("n", 1, "Number of passwords to generate")
	noUpper := flag.Bool("no-upper", false, "Exclude uppercase letters")
	noLower := flag.Bool("no-lower", false, "Exclude lowercase letters")
	noDigits := flag.Bool("no-digits", false, "Exclude digits")
	noSymbols := flag.Bool("no-symbols", false, "Exclude symbols")
	excludeAmbiguous := flag.Bool("no-ambiguous", false, "Exclude ambiguous characters (0O1lI)")
	simple := flag.Bool("simple", false, "Generate simple password (letters and digits only)")

	flag.Parse()

	// Build configuration
	config := PasswordConfig{
		Length:           *length,
		Count:            *count,
		IncludeUpper:     !*noUpper,
		IncludeLower:     !*noLower,
		IncludeDigits:    !*noDigits,
		IncludeSymbols:   !*noSymbols && !*simple,
		ExcludeAmbiguous: *excludeAmbiguous,
	}

	// Validate
	if config.Length < 4 {
		fmt.Println("❌ Password length must be at least 4 characters")
		os.Exit(1)
	}

	if !config.IncludeUpper && !config.IncludeLower && !config.IncludeDigits && !config.IncludeSymbols {
		fmt.Println("❌ At least one character type must be enabled")
		os.Exit(1)
	}

	// Generate
	generator := NewPasswordGenerator(config)

	fmt.Println("🔐 Go Password Generator")
	fmt.Println(strings.Repeat("=", 50))
	fmt.Printf("📏 Length: %d | 🔢 Count: %d\n", config.Length, config.Count)
	fmt.Printf("📊 Character Set: %d characters\n", len(generator.CharSet))
	fmt.Printf("💡 Complexity: %s\n", strings.Join(generator.GetComplexity(), ", "))
	fmt.Printf("🛡️  Strength: %s\n", generator.CalculateStrength())
	fmt.Println(strings.Repeat("-", 50))
	fmt.Println()

	passwords, err := generator.GenerateMultiple()
	if err != nil {
		fmt.Printf("❌ Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("🎲 Generated Passwords:")
	fmt.Println()
	for i, pwd := range passwords {
		if config.Count > 1 {
			fmt.Printf("  %2d. %s\n", i+1, pwd)
		} else {
			fmt.Printf("  %s\n", pwd)
		}
	}
	fmt.Println()
	fmt.Println("✅ Passwords generated using cryptographically secure random numbers")
}
