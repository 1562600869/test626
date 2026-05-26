package main

import (
	"bufio"
	"context"
	"crypto/tls"
	"flag"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

type Link struct {
	Text string
	URL  string
}

func cleanMarkdownText(text string) string {
	re := regexp.MustCompile(`[*_~\[\]()` + "`" + `]`)
	cleaned := re.ReplaceAllString(text, "")
	return strings.TrimSpace(cleaned)
}

func extractLinks(content string) []Link {
	re := regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)
	matches := re.FindAllStringSubmatch(content, -1)

	var links []Link
	for _, match := range matches {
		if len(match) == 3 {
			links = append(links, Link{
				Text: cleanMarkdownText(match[1]),
				URL:  strings.TrimSpace(match[2]),
			})
		}
	}
	return links
}

func checkLink(url string) (int, bool, string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	req, err := http.NewRequestWithContext(ctx, "HEAD", url, nil)
	if err != nil {
		return 0, false, err.Error()
	}

	resp, err := client.Do(req)
	if err != nil {
		return 0, false, err.Error()
	}
	defer resp.Body.Close()

	valid := resp.StatusCode == 200 || resp.StatusCode == 301 || resp.StatusCode == 302
	return resp.StatusCode, valid, ""
}

func main() {
	filePath := flag.String("file", "", "Path to the Markdown file")
	check := flag.Bool("check", false, "Check if links are accessible")
	flag.Parse()

	if *filePath == "" {
		fmt.Println("Error: --file parameter is required")
		flag.Usage()
		os.Exit(1)
	}

	file, err := os.Open(*filePath)
	if err != nil {
		fmt.Printf("Error opening file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	var content strings.Builder
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		content.WriteString(scanner.Text() + "\n")
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("Error reading file: %v\n", err)
		os.Exit(1)
	}

	links := extractLinks(content.String())

	if len(links) == 0 {
		fmt.Println("No links found in the Markdown file.")
		return
	}

	if *check {
		fmt.Println("Checking links...")
		fmt.Println(strings.Repeat("-", 80))
		for _, link := range links {
			statusCode, valid, errMsg := checkLink(link.URL)
			status := "INVALID"
			if valid {
				status = "VALID"
			}
			if statusCode > 0 {
				fmt.Printf("[%s] %s -> %s (Status: %d)\n", status, link.Text, link.URL, statusCode)
			} else {
				if strings.Contains(errMsg, "context deadline exceeded") {
					errMsg = "timeout"
				}
				fmt.Printf("[%s] %s -> %s (Error: %s)\n", status, link.Text, link.URL, errMsg)
			}
		}
	} else {
		for _, link := range links {
			fmt.Printf("%s -> %s\n", link.Text, link.URL)
		}
	}
}
