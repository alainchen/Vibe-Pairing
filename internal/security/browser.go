package security

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// BrowserProfile represents a safe browser launch configuration
// that prevents fingerprint leakage (WebRTC, timezone, language).
type BrowserProfile struct {
	// Target country code (e.g., "JP") to align fingerprint
	Country string
	// Timezone to spoof (e.g., "Asia/Tokyo")
	Timezone string
	// Language code (e.g., "ja")
	Language string
	// SOCKS5 proxy address for the browser (if applicable)
	ProxyAddr string
}

// ChromeSafetyFlags returns Chrome command-line flags that prevent
// fingerprint leakage while maintaining usability.
func ChromeSafetyFlags(profile *BrowserProfile) []string {
	flags := []string{
		// Disable WebRTC to prevent IP leak
		"--disable-features=WebRtcHideLocalIpsWithMdns",
		"--enforce-webrtc-ip-permission-check",
		"--webrtc-ip-handling-policy=disable_non_proxied_udp",

		// Disable features that can leak info
		"--disable-background-networking",
		"--disable-client-side-phishing-detection",
		"--disable-default-apps",

		// Use separate profile to avoid contamination
		"--user-data-dir=" + getSafeBrowserProfileDir(),
		"--no-first-run",
		"--no-default-browser-check",
	}

	if profile != nil {
		// Timezone override
		if profile.Timezone != "" {
			flags = append(flags, "--timezone="+profile.Timezone)
		}

		// Language override
		if profile.Language != "" {
			flags = append(flags, "--lang="+profile.Language)
			flags = append(flags, "--accept-lang="+profile.Language)
		}

		// Proxy configuration
		if profile.ProxyAddr != "" {
			flags = append(flags, "--proxy-server=socks5://"+profile.ProxyAddr)
		}
	}

	return flags
}

// LaunchSafeBrowser launches Chrome with anti-fingerprint settings.
// Returns the command that was launched, or an error.
func LaunchSafeBrowser(profile *BrowserProfile) error {
	chromePath := findChrome()
	if chromePath == "" {
		return fmt.Errorf("Chrome not found. Please install Google Chrome")
	}

	flags := ChromeSafetyFlags(profile)
	args := append(flags, "https://browserleaks.com/webrtc") // Open leak test page

	cmd := exec.Command(chromePath, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to launch Chrome: %w", err)
	}

	return nil
}

// GenerateBrowserScript generates a .bat/.sh script that launches
// a safe browser session. Users can double-click this to start.
func GenerateBrowserScript(profile *BrowserProfile, outputPath string) error {
	chromePath := findChrome()
	if chromePath == "" {
		return fmt.Errorf("Chrome not found")
	}

	flags := ChromeSafetyFlags(profile)

	var script string

	if runtime.GOOS == "windows" {
		// Windows .bat script
		flagStr := strings.Join(flags, " ")
		script = fmt.Sprintf(`@echo off
echo ====================================
echo  Vide-Pairing Safe Browser Launcher
echo ====================================
echo.
echo WebRTC: DISABLED
echo Timezone: %s
echo Language: %s
echo Proxy: %s
echo.
echo Opening browserleaks.com/webrtc for verification...
echo.
start "" "%s" %s
`, profile.Timezone, profile.Language, profile.ProxyAddr, chromePath, flagStr)
	} else {
		// Unix shell script
		flagStr := strings.Join(flags, " \\\n    ")
		script = fmt.Sprintf(`#!/bin/bash
echo "Vide-Pairing Safe Browser Launcher"
echo "WebRTC: DISABLED | TZ: %s | Lang: %s"
"%s" \
    %s &
`, profile.Timezone, profile.Language, chromePath, flagStr)
	}

	return os.WriteFile(outputPath, []byte(script), 0755)
}

// findChrome locates the Chrome executable on the system.
func findChrome() string {
	if runtime.GOOS != "windows" {
		paths := []string{
			"/usr/bin/google-chrome",
			"/usr/bin/google-chrome-stable",
			"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
		}
		for _, p := range paths {
			if _, err := os.Stat(p); err == nil {
				return p
			}
		}
		return ""
	}

	// Windows
	candidates := []string{
		filepath.Join(os.Getenv("PROGRAMFILES"), "Google", "Chrome", "Application", "chrome.exe"),
		filepath.Join(os.Getenv("PROGRAMFILES(X86)"), "Google", "Chrome", "Application", "chrome.exe"),
		filepath.Join(os.Getenv("LOCALAPPDATA"), "Google", "Chrome", "Application", "chrome.exe"),
	}

	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

// getSafeBrowserProfileDir returns a dedicated profile directory for safe browsing.
func getSafeBrowserProfileDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".vide-pairing", "chrome-profile")
}

// CountryToProfile maps a country code to a browser fingerprint profile.
func CountryToProfile(country string) *BrowserProfile {
	profiles := map[string]*BrowserProfile{
		"JP": {Country: "JP", Timezone: "Asia/Tokyo", Language: "ja"},
		"US": {Country: "US", Timezone: "America/New_York", Language: "en-US"},
		"KR": {Country: "KR", Timezone: "Asia/Seoul", Language: "ko"},
		"SG": {Country: "SG", Timezone: "Asia/Singapore", Language: "en-SG"},
		"HK": {Country: "HK", Timezone: "Asia/Hong_Kong", Language: "zh-HK"},
		"TW": {Country: "TW", Timezone: "Asia/Taipei", Language: "zh-TW"},
		"GB": {Country: "GB", Timezone: "Europe/London", Language: "en-GB"},
		"DE": {Country: "DE", Timezone: "Europe/Berlin", Language: "de"},
		"AU": {Country: "AU", Timezone: "Australia/Sydney", Language: "en-AU"},
	}

	if p, ok := profiles[country]; ok {
		return p
	}

	return &BrowserProfile{
		Country:  country,
		Timezone: "UTC",
		Language: "en",
	}
}

// FixSystemTimezone changes the system timezone on Windows.
// Returns the command to execute (requires admin privileges).
func FixSystemTimezone(country string) (string, error) {
	tzMap := map[string]string{
		"JP": "Tokyo Standard Time",
		"US": "Eastern Standard Time",
		"KR": "Korea Standard Time",
		"SG": "Singapore Standard Time",
		"HK": "China Standard Time",
		"TW": "Taipei Standard Time",
		"GB": "GMT Standard Time",
		"DE": "W. Europe Standard Time",
		"AU": "AUS Eastern Standard Time",
	}

	winTZ, ok := tzMap[country]
	if !ok {
		return "", fmt.Errorf("unknown country code: %s", country)
	}

	if runtime.GOOS == "windows" {
		return fmt.Sprintf("tzutil /s \"%s\"", winTZ), nil
	}

	// Unix
	ianaMap := map[string]string{
		"JP": "Asia/Tokyo", "US": "America/New_York", "KR": "Asia/Seoul",
		"SG": "Asia/Singapore", "HK": "Asia/Hong_Kong", "TW": "Asia/Taipei",
		"GB": "Europe/London", "DE": "Europe/Berlin", "AU": "Australia/Sydney",
	}
	iana := ianaMap[country]
	return fmt.Sprintf("sudo timedatectl set-timezone %s", iana), nil
}
