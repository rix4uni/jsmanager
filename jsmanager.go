package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"

	"github.com/rix4uni/jsmanager/banner"
	"github.com/spf13/pflag"
)

func main() {
	// Parse flags
	concurrent := pflag.IntP("concurrent", "c", 50, "Number of domains to process concurrently")
	silent := pflag.Bool("silent", false, "Silent mode")
	version := pflag.Bool("version", false, "Print the version of the tool and exit")
	pflag.Parse()

	if *version {
		banner.PrintBanner()
		banner.PrintVersion()
		os.Exit(0)
	}

	if !*silent {
		banner.PrintBanner()
	}

	scanner := bufio.NewScanner(os.Stdin)
	
	// Global unique URLs collection
	var mu sync.Mutex
	globalUrls := make(map[string]bool)
	
	// Channel to limit concurrent processing
	semaphore := make(chan struct{}, *concurrent)
	var wg sync.WaitGroup
	
	for scanner.Scan() {
		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}
		
		wg.Add(1)
		semaphore <- struct{}{} // Acquire semaphore
		
		go func(domain string) {
			defer wg.Done()
			defer func() { <-semaphore }() // Release semaphore
			
			// Process the domain
			if err := processDomain(domain, &globalUrls, &mu); err != nil {
				fmt.Fprintf(os.Stderr, "Error processing %s: %v\n", domain, err)
			}
		}(input)
	}
	
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
		os.Exit(1)
	}
	
	// Wait for all goroutines to complete
	wg.Wait()
}

func processDomain(input string, globalUrls *map[string]bool, globalMu *sync.Mutex) error {
	// Step 1: Get target using httpx
	target, err := runCommand("httpx", []string{"-duc", "-silent"}, input)
	if err != nil {
		return fmt.Errorf("httpx failed: %v", err)
	}
	
	if target == "" {
		return nil
	}
	
	// Step 2: Run all 4 tools in parallel
	var wg sync.WaitGroup
	var mu sync.Mutex
	allUrls := make(map[string]bool)
	
	tools := []struct {
		name    string
		command string
		args    []string
	}{
		{"subjs", "subjs", []string{}},
		{"getJS", "getJS", []string{"--complete"}},
		{"jscrawler", "jscrawler", []string{"--silent", "--complete", "--timeout", "15", "--threads", "50"}},
		{"jsluice", "jsluice", []string{"urls", "--no-check-certificate", "--concurrency", "5"}},
	}
	
	for _, tool := range tools {
		wg.Add(1)
		go func(toolName, cmd string, args []string) {
			defer wg.Done()
			
			var output string
			var err error
			
			if toolName == "jsluice" {
				// jsluice needs special handling with jq
				rawOutput, err := runCommand(cmd, args, target)
				if err != nil {
					return
				}
				
				// Parse JSON output and extract .url field
				output, err = runCommand("jq", []string{"-r", ".url"}, rawOutput)
				if err != nil {
					return
				}
			} else {
				output, err = runCommand(cmd, args, target)
				if err != nil {
					return
				}
			}
			
			// Add URLs to the map
			urls := strings.Split(output, "\n")
			mu.Lock()
			for _, url := range urls {
				url = strings.TrimSpace(url)
				if url != "" {
					allUrls[url] = true
				}
			}
			mu.Unlock()
		}(tool.name, tool.command, tool.args)
	}
	
	// Wait for all tools to complete
	wg.Wait()
	
	// Step 3: Filter URLs (remove .json files, keep only .js files)
	jsUrls := make([]string, 0)
	jsRegex := regexp.MustCompile(`\.js$`)
	jsonRegex := regexp.MustCompile(`(?i)\.json`)
	
	for url := range allUrls {
		if !jsonRegex.MatchString(url) && jsRegex.MatchString(url) {
			jsUrls = append(jsUrls, url)
		}
	}
	
	if len(jsUrls) == 0 {
		return nil
	}
	
	// Step 4: Verify with httpx and filter by status code 200
	jsUrlsInput := strings.Join(jsUrls, "\n")
	httpxOutput, err := runCommand("httpx", []string{"-duc", "-silent", "-mc", "200", "-fl", "0"}, jsUrlsInput)
	if err != nil {
		return fmt.Errorf("httpx verification failed: %v", err)
	}
	
	// Print verified URLs immediately (only if not already printed)
	lines := strings.Split(httpxOutput, "\n")
	globalMu.Lock()
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" && !(*globalUrls)[line] {
			(*globalUrls)[line] = true
			globalMu.Unlock()
			fmt.Println(line)
			globalMu.Lock()
		}
	}
	globalMu.Unlock()
	
	return nil
}

func runCommand(command string, args []string, input string) (string, error) {
	cmd := exec.Command(command, args...)
	
	// Provide input via stdin
	if input != "" {
		cmd.Stdin = strings.NewReader(input)
	}
	
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("command failed: %v, output: %s", err, string(output))
	}
	
	return string(output), nil
}
