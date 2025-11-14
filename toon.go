package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"strings"
	"time"

	"github.com/tebeka/selenium"
	"github.com/tebeka/selenium/chrome"
)

// Company structure from your JSON
type Company struct {
	Name       string `json:"company"`
	Slug       string `json:"slug"`
	Search     string `json:"search"`
	MinConnect int    `json:"min_connect"`
}

// Config structure for credentials
type Config struct {
	LinkedInEmail    string `json:"linkedin_email"`
	LinkedInPassword string `json:"linkedin_password"`
	OpenAIKey        string `json:"openai_key"`
	ChromeDriverPath string `json:"chromedriver_path"`
}

// Logger setup
var (
	InfoLogger  *log.Logger
	ErrorLogger *log.Logger
)

func initLogger() {
	// Create logs directory if not exists
	os.MkdirAll("logs", os.ModePerm)

	logFile, err := os.OpenFile("logs/automation.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0666)
	if err != nil {
		log.Fatal(err)
	}

	InfoLogger = log.New(logFile, "INFO: ", log.Ldate|log.Ltime|log.Lshortfile)
	ErrorLogger = log.New(logFile, "ERROR: ", log.Ldate|log.Ltime|log.Lshortfile)
}

func main() {
	initLogger()
	InfoLogger.Println("=== LinkedIn Automation Started ===")
	fmt.Println("🚀 LinkedIn Automation Script Starting...")

	// Load configuration
	config, err := loadConfig("config.json")
	if err != nil {
		ErrorLogger.Printf("Failed to load config: %v", err)
		fmt.Printf("❌ Error: Please create config.json with your credentials\n")
		return
	}

	// Load company data
	companies, err := loadCompanies("toon-temp.json")
	if err != nil {
		ErrorLogger.Printf("Failed to load companies: %v", err)
		fmt.Printf("❌ Error loading toon-temp.json: %v\n", err)
		return
	}

	fmt.Printf("✅ Loaded %d companies from toon-temp.json\n", len(companies))
	InfoLogger.Printf("Loaded %d companies", len(companies))

	// Initialize Selenium WebDriver
	wd, err := initSelenium(config.ChromeDriverPath)
	if err != nil {
		ErrorLogger.Printf("Failed to initialize Selenium: %v", err)
		fmt.Printf("❌ Error initializing browser: %v\n", err)
		return
	}
	defer wd.Quit()

	// Login to LinkedIn
	fmt.Println("🔐 Logging into LinkedIn...")
	if err := loginLinkedIn(wd, config.LinkedInEmail, config.LinkedInPassword); err != nil {
		ErrorLogger.Printf("Login failed: %v", err)
		fmt.Printf("❌ Login failed: %v\n", err)
		return
	}
	fmt.Println("✅ Successfully logged in!")
	InfoLogger.Println("Successfully logged in to LinkedIn")

	// Process each company
	for i, company := range companies {
		fmt.Printf("\n[%d/%d] Processing: %s\n", i+1, len(companies), company.Name)
		InfoLogger.Printf("Processing company: %s", company.Name)

		err := processCompany(wd, company)
		if err != nil {
			ErrorLogger.Printf("Error processing %s: %v", company.Name, err)
			fmt.Printf("⚠️  Error: %v\n", err)
		}

		// Random delay between companies to avoid detection
		sleepTime := time.Duration(10+randInt(10)) * time.Second
		fmt.Printf("⏳ Waiting %v before next company...\n", sleepTime)
		time.Sleep(sleepTime)
	}

	fmt.Println("\n✅ Automation completed!")
	InfoLogger.Println("=== LinkedIn Automation Completed ===")
}

func loadConfig(filename string) (*Config, error) {
	data, err := ioutil.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var config Config
	err = json.Unmarshal(data, &config)
	return &config, err
}

func loadCompanies(filename string) ([]Company, error) {
	data, err := ioutil.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var companies []Company
	err = json.Unmarshal(data, &companies)
	return companies, err
}

func initSelenium(chromeDriverPath string) (selenium.WebDriver, error) {
	// Start ChromeDriver service
	service, err := selenium.NewChromeDriverService(chromeDriverPath, 9515)
	if err != nil {
		return nil, fmt.Errorf("ChromeDriver service error: %v", err)
	}

	// Configure Chrome options
	caps := selenium.Capabilities{"browserName": "chrome"}
	chromeCaps := chrome.Capabilities{
		Args: []string{
			"--disable-blink-features=AutomationControlled",
			"--disable-dev-shm-usage",
			"--no-sandbox",
			"--disable-gpu",
			"--window-size=1920,1080",
			"--user-agent=Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
		},
		ExcludeSwitches: []string{"enable-automation"},
		Prefs: map[string]interface{}{
			"profile.default_content_setting_values.notifications": 2,
		},
	}
	caps.AddChrome(chromeCaps)

	// Create WebDriver
	wd, err := selenium.NewRemote(caps, "http://localhost:9515/wd/hub")
	if err != nil {
		service.Stop()
		return nil, fmt.Errorf("WebDriver creation error: %v", err)
	}

	return wd, nil
}

func loginLinkedIn(wd selenium.WebDriver, email, password string) error {
	// Navigate to LinkedIn login
	if err := wd.Get("https://www.linkedin.com/login"); err != nil {
		return err
	}

	time.Sleep(3 * time.Second)

	// Enter email
	emailField, err := wd.FindElement(selenium.ByID, "username")
	if err != nil {
		return fmt.Errorf("email field not found: %v", err)
	}
	emailField.SendKeys(email)

	// Enter password
	passwordField, err := wd.FindElement(selenium.ByID, "password")
	if err != nil {
		return fmt.Errorf("password field not found: %v", err)
	}
	passwordField.SendKeys(password)

	// Click login button
	loginButton, err := wd.FindElement(selenium.ByCSSSelector, "button[type='submit']")
	if err != nil {
		return fmt.Errorf("login button not found: %v", err)
	}
	loginButton.Click()

	time.Sleep(5 * time.Second)

	// Check if login was successful
	currentURL, _ := wd.CurrentURL()
	if strings.Contains(currentURL, "/checkpoint/") || strings.Contains(currentURL, "/login") {
		fmt.Println("⚠️  Verification required! Please solve CAPTCHA or verify manually in the browser.")
		fmt.Println("⏳ Waiting 60 seconds for manual verification...")
		time.Sleep(60 * time.Second)
		
		// Check again after manual verification
		currentURL, _ = wd.CurrentURL()
		if strings.Contains(currentURL, "/checkpoint/") || strings.Contains(currentURL, "/login") {
			return fmt.Errorf("login failed - verification not completed")
		}
	}

	return nil
}

func processCompany(wd selenium.WebDriver, company Company) error {
	// Search for company employees on LinkedIn
	searchQuery := fmt.Sprintf("https://www.linkedin.com/search/results/people/?keywords=%s&origin=FACETED_SEARCH", 
		strings.ReplaceAll(company.Search, " ", "%20"))
	
	if err := wd.Get(searchQuery); err != nil {
		return fmt.Errorf("failed to search: %v", err)
	}

	time.Sleep(5 * time.Second)

	// Find all "Connect" buttons
	connectButtons, err := wd.FindElements(selenium.ByXPATH, 
		"//button[contains(@aria-label, 'Invite') or contains(., 'Connect')]")
	if err != nil || len(connectButtons) == 0 {
		fmt.Printf("⚠️  No connection buttons found for %s\n", company.Name)
		InfoLogger.Printf("No connections found for %s - skipping", company.Name)
		return nil
	}

	connected := 0
	maxConnections := company.MinConnect

	// Try to connect with found people
	for i, button := range connectButtons {
		if connected >= maxConnections {
			break
		}

		// Check if button is visible and enabled
		isDisplayed, _ := button.IsDisplayed()
		isEnabled, _ := button.IsEnabled()

		if !isDisplayed || !isEnabled {
			continue
		}

		// Get person's name (optional, for logging)
		personName := getPersonName(wd, i)

		// Click connect button
		err := button.Click()
		if err != nil {
			continue
		}

		time.Sleep(2 * time.Second)

		// Handle "Add a note" popup if appears
		handleConnectionPopup(wd)

		connected++
		fmt.Printf("  ✓ Connected with person %d from %s\n", connected, company.Name)
		InfoLogger.Printf("Connected with person from %s (Name: %s)", company.Name, personName)

		// Random delay between connections
		time.Sleep(time.Duration(3+randInt(5)) * time.Second)
	}

	if connected > 0 {
		fmt.Printf("✅ Successfully sent %d connection requests to %s\n", connected, company.Name)
	} else {
		fmt.Printf("⚠️  No connections made for %s\n", company.Name)
	}

	return nil
}

func getPersonName(wd selenium.WebDriver, index int) string {
	// Try to get person's name from search results
	nameElements, err := wd.FindElements(selenium.ByXPATH, 
		"//span[@aria-hidden='true' and contains(@class, 'entity-result__title')]")
	if err != nil || len(nameElements) <= index {
		return "Unknown"
	}

	name, _ := nameElements[index].Text()
	return name
}

func handleConnectionPopup(wd selenium.WebDriver) {
	// Check if "Add a note" modal appears
	sendButton, err := wd.FindElement(selenium.ByXPATH, 
		"//button[contains(@aria-label, 'Send without a note') or contains(., 'Send without a note')]")
	if err == nil {
		sendButton.Click()
		time.Sleep(2 * time.Second)
		return
	}

	// Alternative: look for "Send" button
	sendBtn, err := wd.FindElement(selenium.ByXPATH, "//button[contains(., 'Send')]")
	if err == nil {
		sendBtn.Click()
		time.Sleep(2 * time.Second)
	}
}

func randInt(max int) int {
	// Simple random number generator
	return int(time.Now().UnixNano() % int64(max))
}