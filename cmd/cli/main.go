package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/lollipopkit/exa"
	"github.com/spf13/cobra"
)

var (
	apiKey     string
	baseURL    string
	outputFmt  string
	numResults int
	searchType string
)

func main() {
	var rootCmd = &cobra.Command{
		Use:   "exa",
		Short: "Exa API CLI client",
		Long:  `A command-line interface for the Exa API, enabling powerful search and content retrieval.`,
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			if apiKey == "" {
				apiKey = os.Getenv("EXA_API_KEY")
				if apiKey == "" {
					log.Fatal("API key is required. Set EXA_API_KEY environment variable or use --api-key flag")
				}
			}
		},
	}

	rootCmd.PersistentFlags().StringVar(&apiKey, "api-key", "", "Exa API key (or set EXA_API_KEY env var)")
	rootCmd.PersistentFlags().StringVar(&baseURL, "base-url", "", "Custom base URL (default: https://api.exa.ai)")
	rootCmd.PersistentFlags().StringVarP(&outputFmt, "output", "o", "table", "Output format: table, json")
	rootCmd.PersistentFlags().IntVar(&numResults, "num-results", 10, "Number of results to return")
	rootCmd.PersistentFlags().StringVar(&searchType, "search-type", "neural", "Search type: neural, fast, auto, deep")

	// Search command
	var searchCmd = &cobra.Command{
		Use:   "search [query]",
		Short: "Search for content",
		Args:  cobra.ExactArgs(1),
		RunE:  runSearch,
	}
	searchCmd.Flags().StringSlice("include-domains", nil, "Domains to include in search")
	searchCmd.Flags().StringSlice("exclude-domains", nil, "Domains to exclude from search")
	searchCmd.Flags().Bool("include-contents", false, "Include full content in results")
	rootCmd.AddCommand(searchCmd)

	// Contents command
	var contentsCmd = &cobra.Command{
		Use:   "contents [urls...]",
		Short: "Retrieve contents for URLs or IDs",
		Args:  cobra.MinimumNArgs(1),
		RunE:  runContents,
	}
	contentsCmd.Flags().StringSlice("ids", nil, "Content IDs to retrieve")
	contentsCmd.Flags().Bool("highlights", false, "Include highlights")
	contentsCmd.Flags().Bool("summary", false, "Include summary")
	rootCmd.AddCommand(contentsCmd)

	// Similar command
	var similarCmd = &cobra.Command{
		Use:   "similar [url|id|text]",
		Short: "Find similar content",
		Args:  cobra.ExactArgs(1),
		RunE:  runSimilar,
	}
	similarCmd.Flags().StringSlice("include-domains", nil, "Domains to include")
	similarCmd.Flags().StringSlice("exclude-domains", nil, "Domains to exclude")
	similarCmd.Flags().Bool("include-contents", false, "Include full content in results")
	rootCmd.AddCommand(similarCmd)

	// Answer command
	var answerCmd = &cobra.Command{
		Use:   "answer [question]",
		Short: "Get AI-generated answer with citations",
		Args:  cobra.ExactArgs(1),
		RunE:  runAnswer,
	}
	answerCmd.Flags().Bool("include-contents", false, "Include full content in results")
	rootCmd.AddCommand(answerCmd)

	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err)
	}
}

func createClient() (*exa.Client, error) {
	opts := []exa.ClientOption{}
	if baseURL != "" {
		opts = append(opts, exa.WithBaseURL(baseURL))
	}
	return exa.NewClient(apiKey, opts...)
}

func parseSearchType(t string) exa.SearchType {
	switch strings.ToLower(t) {
	case "neural":
		return exa.SearchTypeNeural
	case "fast":
		return exa.SearchTypeFast
	case "auto":
		return exa.SearchTypeAuto
	case "deep":
		return exa.SearchTypeDeep
	default:
		return exa.SearchTypeNeural
	}
}

func runSearch(cmd *cobra.Command, args []string) error {
	client, err := createClient()
	if err != nil {
		return err
	}

	includeDomains, _ := cmd.Flags().GetStringSlice("include-domains")
	excludeDomains, _ := cmd.Flags().GetStringSlice("exclude-domains")
	includeContents, _ := cmd.Flags().GetBool("include-contents")

	req := exa.SearchRequest{
		Query:          args[0],
		NumResults:     numResults,
		Type:           parseSearchType(searchType),
		IncludeDomains: includeDomains,
		ExcludeDomains: excludeDomains,
	}

	if includeContents {
		req.Contents = &exa.ContentsRequest{
			Text: exa.BoolValue[exa.TextOptions](true),
		}
	}

	resp, err := client.Search(cmd.Context(), req)
	if err != nil {
		return err
	}

	return outputResults(resp)
}

func runContents(cmd *cobra.Command, args []string) error {
	client, err := createClient()
	if err != nil {
		return err
	}

	ids, _ := cmd.Flags().GetStringSlice("ids")
	highlights, _ := cmd.Flags().GetBool("highlights")
	summary, _ := cmd.Flags().GetBool("summary")

	req := exa.ContentsRequestBody{
		URLs: args,
		IDs:  ids,
	}

	var contentsReq exa.ContentsRequest
	if highlights {
		contentsReq.Highlights = &exa.HighlightsRequest{}
	}
	if summary {
		contentsReq.Summary = &exa.SummaryRequest{}
	}
	if highlights || summary {
		req.ContentsRequest = contentsReq
	}

	resp, err := client.Contents(cmd.Context(), req)
	if err != nil {
		return err
	}

	return outputResults(resp)
}

func runSimilar(cmd *cobra.Command, args []string) error {
	client, err := createClient()
	if err != nil {
		return err
	}

	includeDomains, _ := cmd.Flags().GetStringSlice("include-domains")
	excludeDomains, _ := cmd.Flags().GetStringSlice("exclude-domains")
	includeContents, _ := cmd.Flags().GetBool("include-contents")

	req := exa.SimilarRequest{
		NumResults:     numResults,
		IncludeDomains: includeDomains,
		ExcludeDomains: excludeDomains,
	}

	// Determine if input is URL, ID, or text
	input := args[0]
	if strings.HasPrefix(input, "http") {
		req.URL = input
	} else if len(input) < 50 && !strings.Contains(input, " ") {
		req.ID = input
	} else {
		req.Text = input
	}

	if includeContents {
		req.Contents = &exa.ContentsRequest{
			Text: exa.BoolValue[exa.TextOptions](true),
		}
	}

	resp, err := client.FindSimilar(cmd.Context(), req)
	if err != nil {
		return err
	}

	return outputResults(resp)
}

func runAnswer(cmd *cobra.Command, args []string) error {
	client, err := createClient()
	if err != nil {
		return err
	}

	includeContents, _ := cmd.Flags().GetBool("include-contents")

	req := exa.AnswerRequest{
		Query:      args[0],
		NumResults: numResults,
		Type:       parseSearchType(searchType),
	}

	if includeContents {
		req.Contents = &exa.ContentsRequest{
			Text: exa.BoolValue[exa.TextOptions](true),
		}
	}

	resp, err := client.Answer(cmd.Context(), req)
	if err != nil {
		return err
	}

	return outputResults(resp)
}

func outputResults(resp any) error {
	switch outputFmt {
	case "json":
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		encoder.SetEscapeHTML(false)
		return encoder.Encode(resp)
	default:
		return formatTable(resp)
	}
}

func formatTable(resp any) error {
	switch r := resp.(type) {
	case *exa.SearchResponse:
		fmt.Printf("Search Results (%s, %d results)\n", r.ResolvedSearchType, len(r.Results))
		fmt.Println(strings.Repeat("=", 60))
		for i, result := range r.Results {
			fmt.Printf("%d. %s\n", i+1, result.Title)
			fmt.Printf("   URL: %s\n", result.URL)
			if result.Author != "" {
				fmt.Printf("   Author: %s\n", result.Author)
			}
			if result.PublishedDate != "" {
				fmt.Printf("   Published: %s\n", result.PublishedDate)
			}
			if result.Text != "" {
				text := result.Text
				if len(text) > 200 {
					text = text[:200] + "..."
				}
				fmt.Printf("   Text: %s\n", text)
			}
			fmt.Println()
		}
		if r.CostDollars != nil {
			fmt.Printf("Cost: $%.6f\n", r.CostDollars.Total)
		}

	case *exa.ContentsResponse:
		fmt.Printf("Contents (%d results)\n", len(r.Results))
		fmt.Println(strings.Repeat("=", 60))
		for i, result := range r.Results {
			fmt.Printf("%d. %s\n", i+1, result.Title)
			fmt.Printf("   URL: %s\n", result.URL)
			if result.Text != "" {
				fmt.Printf("   Content: %s\n", result.Text)
			}
			if len(result.Highlights) > 0 {
				fmt.Printf("   Highlights: %v\n", result.Highlights)
			}
			if result.Summary != "" {
				fmt.Printf("   Summary: %s\n", result.Summary)
			}
			fmt.Println()
		}
		if r.CostDollars != nil {
			fmt.Printf("Cost: $%.6f\n", r.CostDollars.Total)
		}

	case *exa.SimilarResponse:
		fmt.Printf("Similar Results (%d results)\n", len(r.Results))
		fmt.Println(strings.Repeat("=", 60))
		for i, result := range r.Results {
			fmt.Printf("%d. %s\n", i+1, result.Title)
			fmt.Printf("   URL: %s\n", result.URL)
			if result.Author != "" {
				fmt.Printf("   Author: %s\n", result.Author)
			}
			if result.PublishedDate != "" {
				fmt.Printf("   Published: %s\n", result.PublishedDate)
			}
			if result.Text != "" {
				text := result.Text
				if len(text) > 200 {
					text = text[:200] + "..."
				}
				fmt.Printf("   Text: %s\n", text)
			}
			fmt.Println()
		}
		if r.CostDollars != nil {
			fmt.Printf("Cost: $%.6f\n", r.CostDollars.Total)
		}

	case *exa.AnswerResponse:
		fmt.Printf("Answer:\n%s\n\n", r.Answer)
		if len(r.Results) > 0 {
			fmt.Printf("Sources (%d):\n", len(r.Results))
			fmt.Println(strings.Repeat("=", 60))
			for i, result := range r.Results {
				fmt.Printf("%d. %s\n", i+1, result.Title)
				fmt.Printf("   URL: %s\n", result.URL)
			}
		}
		if r.CostDollars != nil {
			fmt.Printf("Cost: $%.6f\n", r.CostDollars.Total)
		}

	default:
		return fmt.Errorf("unknown response type: %T", resp)
	}
	return nil
}
