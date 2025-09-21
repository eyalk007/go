package main

import "fmt"

// FAKE secrets for frogbot testing - these are completely fake
const (
	// Pattern that looks like AWS but is clearly fake
	TestAwsAccessKey = "AKIA_FROGBOT_TEST_KEY_12345"
	TestAwsSecret    = "frogbot/test/secret/key/abcdefghijklmnop123456789"
	
	// Pattern that looks like GitHub token but is clearly fake  
	TestGitHubToken = "ghp_frogbot_test_token_1234567890abcdef"
	
	// Pattern that looks like API key but is clearly fake
	TestApiKey = "frogbot-test-api-key-1234567890abcdefghijklmnop"
	
	// Database password pattern
	TestDbPassword = "frogbot_test_password_123"
)

func main() {
	fmt.Println("Frogbot test secrets - all fake for testing purposes")
	fmt.Printf("Test AWS Key: %s\n", TestAwsAccessKey)
	fmt.Printf("Test API Key: %s\n", TestApiKey)
}
