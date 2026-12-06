package config

import (
	"bufio"
	"log"
	"os"
	"strings"
)

/**
 * loadDotEnv reads KEY=VALUE pairs from the first existing env file path and
 * populates unset process environment variables without overriding shell values.
 */
func loadDotEnv(candidatePaths ...string) {
	for _, filePath := range candidatePaths {
		fileHandle, openError := os.Open(filePath)
		if openError != nil {
			continue
		}

		parseEnvLines(fileHandle)
		_ = fileHandle.Close()

		return
	}
}

/**
 * parseEnvLines scans each line of an open .env file, ignores blank lines and
 * comments, strips optional quotes, and sets any unset environment variable.
 */
func parseEnvLines(fileHandle *os.File) {
	scanner := bufio.NewScanner(fileHandle)

	for scanner.Scan() {
		trimmedLine := strings.TrimSpace(scanner.Text())
		if trimmedLine == "" || strings.HasPrefix(trimmedLine, "#") {
			continue
		}

		trimmedLine = strings.TrimPrefix(trimmedLine, "export ")
		variableName, rawValue, hasSeparator := strings.Cut(trimmedLine, "=")
		if !hasSeparator {
			continue
		}

		key := strings.TrimSpace(variableName)
		value := stripSurroundingQuotes(strings.TrimSpace(rawValue))
		if key != "" && os.Getenv(key) == "" {
			_ = os.Setenv(key, value)
		}
	}

	if scanError := scanner.Err(); scanError != nil {
		log.Printf("WARNING: failed reading .env file: %v", scanError)
	}
}

/**
 * stripSurroundingQuotes removes matching single or double quotes around a
 * parsed .env value when present.
 */
func stripSurroundingQuotes(rawValue string) string {
	if len(rawValue) >= 2 {
		firstCharacter := rawValue[0]
		lastCharacter := rawValue[len(rawValue)-1]

		if (firstCharacter == '"' && lastCharacter == '"') || (firstCharacter == '\'' && lastCharacter == '\'') {
			return rawValue[1 : len(rawValue)-1]
		}
	}

	return rawValue
}
