package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"

	"github.com/eiannone/keyboard"
	"github.com/fatih/color"
)

// Config represents a single API configuration
type Config struct {
	Name   string `json:"name"`
	URL    string `json:"url"`
	APIKey string `json:"apiKey"`
}

// ConfigFile represents the structure of apiConfig.json
type ConfigFile struct {
	CurrentConfig string   `json:"currentConfig"`
	Configs       []Config `json:"configs"`
}

const (
	configDir  = ".cxs"
	configFile = "apiConfig.json"
)

var (
	// Color definitions
	titleColor   = color.New(color.FgCyan, color.Bold)
	headerColor  = color.New(color.FgYellow, color.Bold)
	selectedColor = color.New(color.FgGreen, color.Bold)
	normalColor   = color.New(color.FgWhite)
	currentColor  = color.New(color.FgMagenta, color.Bold)
	infoColor     = color.New(color.FgBlue)
	errorColor    = color.New(color.FgRed, color.Bold)
	successColor  = color.New(color.FgGreen, color.Bold)
)

func main() {
	configPath := getConfigPath()

	// Ensure config directory exists
	if err := ensureConfigDir(configPath); err != nil {
		errorColor.Printf("❌ Error creating config directory: %v\n", err)
		os.Exit(1)
	}

	// Load or create config file
	configData, err := loadOrCreateConfig(configPath)
	if err != nil {
		errorColor.Printf("❌ Error loading config: %v\n", err)
		os.Exit(1)
	}

	if len(configData.Configs) == 0 {
		errorColor.Println("❌ No configurations found in apiConfig.json")
		fmt.Println("\nPlease add configurations to:", filepath.Join(configPath, configFile))
		os.Exit(1)
	}

	// Display UI and handle selection
	selectedIndex := 0
	for {
		clearScreen()
		displayHeader()
		displayCurrentConfig(configData)
		displayConfigs(configData.Configs, selectedIndex)
		displayInstructions()

		choice, err := getUserInput(&selectedIndex, len(configData.Configs))
		if err != nil {
			continue
		}

		if choice == -1 {
			// User pressed ESC or Q to quit
			fmt.Println("\n👋 Goodbye!")
			return
		}

		if choice >= 0 && choice < len(configData.Configs) {
			// Switch to selected config
			configData.CurrentConfig = configData.Configs[choice].Name
			if err := saveConfig(configPath, configData); err != nil {
				errorColor.Printf("\n❌ Error saving config: %v\n", err)
				waitForKey()
				continue
			}

			clearScreen()
			successColor.Printf("\n✅ Successfully switched to: %s\n", configData.Configs[choice].Name)
			displayConfigDetails(configData.Configs[choice])
			fmt.Println("\nPress any key to continue or ESC to exit...")

			if waitForKeyOrEsc() {
				return
			}
		}
	}
}

func getConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		errorColor.Printf("❌ Error getting home directory: %v\n", err)
		os.Exit(1)
	}
	return filepath.Join(home, configDir)
}

func ensureConfigDir(path string) error {
	return os.MkdirAll(path, 0755)
}

func loadOrCreateConfig(configPath string) (*ConfigFile, error) {
	fullPath := filepath.Join(configPath, configFile)

	// Check if file exists
	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		// Create example config
		exampleConfig := &ConfigFile{
			CurrentConfig: "default",
			Configs: []Config{
				{
					Name:   "default",
					URL:    "https://api.anthropic.com",
					APIKey: "your-api-key-here",
				},
				{
					Name:   "custom",
					URL:    "https://custom-api.example.com",
					APIKey: "your-custom-api-key",
				},
			},
		}

		if err := saveConfig(configPath, exampleConfig); err != nil {
			return nil, err
		}

		infoColor.Printf("ℹ️  Created example config at: %s\n", fullPath)
		infoColor.Println("Please edit this file with your actual configurations.")
		fmt.Println("\nPress any key to continue...")
		waitForKey()

		return exampleConfig, nil
	}

	// Read existing config
	data, err := ioutil.ReadFile(fullPath)
	if err != nil {
		return nil, err
	}

	var config ConfigFile
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

func saveConfig(configPath string, config *ConfigFile) error {
	fullPath := filepath.Join(configPath, configFile)
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}
	return ioutil.WriteFile(fullPath, data, 0644)
}

func clearScreen() {
	fmt.Print("\033[H\033[2J")
}

func displayHeader() {
	titleColor.Println("╔════════════════════════════════════════════════════════════╗")
	titleColor.Println("║        Claude Code Configuration Manager (CXS)            ║")
	titleColor.Println("╚════════════════════════════════════════════════════════════╝")
	fmt.Println()
}

func displayCurrentConfig(configData *ConfigFile) {
	headerColor.Println("📍 Current Configuration:")
	fmt.Println(strings.Repeat("─", 60))

	var current *Config
	for _, cfg := range configData.Configs {
		if cfg.Name == configData.CurrentConfig {
			current = &cfg
			break
		}
	}

	if current != nil {
		currentColor.Printf("  Name:   %s\n", current.Name)
		infoColor.Printf("  URL:    %s\n", current.URL)
		infoColor.Printf("  APIKey: %s\n", maskAPIKey(current.APIKey))
	} else {
		errorColor.Printf("  ⚠️  No active configuration\n")
	}

	fmt.Println(strings.Repeat("─", 60))
	fmt.Println()
}

func displayConfigs(configs []Config, selectedIndex int) {
	headerColor.Println("📋 Available Configurations:")
	fmt.Println(strings.Repeat("─", 60))

	for i, cfg := range configs {
		prefix := fmt.Sprintf(" %d. ", i+1)

		if i == selectedIndex {
			selectedColor.Printf("→ %s%-20s", prefix, cfg.Name)
			fmt.Printf(" │ %s\n", cfg.URL)
		} else {
			normalColor.Printf("  %s%-20s", prefix, cfg.Name)
			fmt.Printf(" │ %s\n", cfg.URL)
		}
	}

	fmt.Println(strings.Repeat("─", 60))
	fmt.Println()
}

func displayInstructions() {
	infoColor.Println("💡 Instructions:")
	fmt.Println("  • Use ↑/↓ arrow keys to navigate")
	fmt.Println("  • Press Enter to select")
	fmt.Println("  • Or type a number (1-9) to select directly")
	fmt.Println("  • Press ESC or Q to quit")
	fmt.Println()
}

func displayConfigDetails(cfg Config) {
	fmt.Println()
	headerColor.Println("Configuration Details:")
	fmt.Println(strings.Repeat("─", 60))
	infoColor.Printf("  Name:   %s\n", cfg.Name)
	infoColor.Printf("  URL:    %s\n", cfg.URL)
	infoColor.Printf("  APIKey: %s\n", maskAPIKey(cfg.APIKey))
	fmt.Println(strings.Repeat("─", 60))
}

func maskAPIKey(key string) string {
	if len(key) <= 8 {
		return "****"
	}
	return key[:4] + "****" + key[len(key)-4:]
}

func getUserInput(selectedIndex *int, maxIndex int) (int, error) {
	if err := keyboard.Open(); err != nil {
		return -1, err
	}
	defer keyboard.Close()

	for {
		char, key, err := keyboard.GetKey()
		if err != nil {
			return -1, err
		}

		switch key {
		case keyboard.KeyArrowUp:
			*selectedIndex = (*selectedIndex - 1 + maxIndex) % maxIndex
			return -2, nil // Signal to redraw
		case keyboard.KeyArrowDown:
			*selectedIndex = (*selectedIndex + 1) % maxIndex
			return -2, nil // Signal to redraw
		case keyboard.KeyEnter:
			return *selectedIndex, nil
		case keyboard.KeyEsc:
			return -1, nil
		}

		// Handle number input
		if char >= '1' && char <= '9' {
			num := int(char - '1')
			if num < maxIndex {
				return num, nil
			}
		}

		// Handle 'q' or 'Q' to quit
		if char == 'q' || char == 'Q' {
			return -1, nil
		}
	}
}

func waitForKey() {
	if err := keyboard.Open(); err != nil {
		return
	}
	defer keyboard.Close()
	keyboard.GetKey()
}

func waitForKeyOrEsc() bool {
	if err := keyboard.Open(); err != nil {
		return false
	}
	defer keyboard.Close()

	_, key, _ := keyboard.GetKey()
	return key == keyboard.KeyEsc
}
