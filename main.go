package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

const (
	graphqlEndpoint = "https://paas-api.pluralsight.com/graphql"
)

// GraphQLRequest represents a GraphQL request
type GraphQLRequest struct {
	Query     string                 `json:"query"`
	Variables map[string]interface{} `json:"variables"`
}

// GraphQLResponse represents a GraphQL response
type GraphQLResponse struct {
	Data   map[string]interface{} `json:"data"`
	Errors []GraphQLError         `json:"errors,omitempty"`
}

// GraphQLError represents a GraphQL error
type GraphQLError struct {
	Message string `json:"message"`
}

// PageInfo represents pagination information
type PageInfo struct {
	HasNextPage bool   `json:"hasNextPage"`
	EndCursor   string `json:"endCursor"`
}

// User represents a user from Pluralsight
type User struct {
	PSUserID  string `json:"psUserId"`
	Email     string `json:"email"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
}

// SkillAssessmentResult represents a skill assessment result
type SkillAssessmentResult struct {
	ID                string `json:"id"`
	PlanID            string `json:"planId"`
	CompletedOn       string `json:"completedOn"`
	QuintileLevel     string `json:"quintileLevel"`
	TotalInteractions int    `json:"totalInteractions"`
	AssessmentID      string `json:"assessmentId"`
	MeasurementType   string `json:"measurementType"`
	SkillName         string `json:"skillName"`
	CreatedOn         string `json:"createdOn"`
	StartedOn         string `json:"startedOn"`
	IsCurrentScore    bool   `json:"isCurrentScore"`
	User              User   `json:"user"`
}

// SkillAssessmentResultsResponse represents the response structure for skill assessment results
type SkillAssessmentResultsResponse struct {
	SkillAssessmentResults struct {
		Nodes    []SkillAssessmentResult `json:"nodes"`
		PageInfo PageInfo                `json:"pageInfo"`
	} `json:"skillAssessmentResults"`
}

var apiKey string

func init() {
	// Load environment variables from .env file
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using system environment variables")
	}

	apiKey = os.Getenv("PLURALSIGHT_API_KEY")
}

func makeGraphQLRequest(query string, variables map[string]interface{}) (*GraphQLResponse, error) {
	reqBody := GraphQLRequest{
		Query:     query,
		Variables: variables,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("error marshaling request: %w", err)
	}

	req, err := http.NewRequest("POST", graphqlEndpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error making request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	var graphqlResp GraphQLResponse
	if err := json.NewDecoder(resp.Body).Decode(&graphqlResp); err != nil {
		return nil, fmt.Errorf("error decoding response: %w", err)
	}

	if len(graphqlResp.Errors) > 0 {
		return nil, fmt.Errorf("GraphQL errors: %v", graphqlResp.Errors)
	}

	return &graphqlResp, nil
}

func fetchSkillAssessmentResults() ([]SkillAssessmentResult, error) {
	query := `
	query skillAssessmentResults($first: Int, $after: String) {
	  skillAssessmentResults(first: $first, after: $after) {
		nodes {
		  id
		  planId
		  completedOn
		  quintileLevel
		  totalInteractions
		  assessmentId
		  measurementType
		  skillName
		  createdOn
		  startedOn
		  isCurrentScore
		  user {
			psUserId
			email
			firstName
			lastName
		  }
		}
		pageInfo {
		  hasNextPage
		  endCursor
		}
	  }
	}
	`

	var allResults []SkillAssessmentResult
	hasNextPage := true
	afterCursor := ""

	for hasNextPage {
		variables := map[string]interface{}{
			"first": 1000,
			"after": afterCursor,
		}

		resp, err := makeGraphQLRequest(query, variables)
		if err != nil {
			return nil, err
		}

		var resultsResp SkillAssessmentResultsResponse
		dataBytes, err := json.Marshal(resp.Data)
		if err != nil {
			return nil, fmt.Errorf("error marshaling data: %w", err)
		}

		if err := json.Unmarshal(dataBytes, &resultsResp); err != nil {
			return nil, fmt.Errorf("error unmarshaling results: %w", err)
		}

		allResults = append(allResults, resultsResp.SkillAssessmentResults.Nodes...)
		fmt.Printf("Fetched %d skill assessment results. Total so far: %d\n",
			len(resultsResp.SkillAssessmentResults.Nodes), len(allResults))

		hasNextPage = resultsResp.SkillAssessmentResults.PageInfo.HasNextPage
		afterCursor = resultsResp.SkillAssessmentResults.PageInfo.EndCursor
	}

	return allResults, nil
}

func boolToString(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

func generateReport(results []SkillAssessmentResult, outputFile string) error {
	// Create reports directory if it doesn't exist
	reportsDir := "reports"
	if err := os.MkdirAll(reportsDir, 0755); err != nil {
		return fmt.Errorf("error creating reports directory: %w", err)
	}

	outputPath := filepath.Join(reportsDir, outputFile)
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("error creating file: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	headers := []string{
		"psUserId",
		"email",
		"firstName",
		"lastName",
		"skillAssessmentResults.quintileLevel",
		"skillAssessmentResults.totalInteractions",
		"skillAssessmentResults.measurementType",
		"skillAssessmentResults.skillName",
		"skillAssessmentResults.createdOn",
		"skillAssessmentResults.startedOn",
		"skillAssessmentResults.isCurrentScore",
	}

	if err := writer.Write(headers); err != nil {
		return fmt.Errorf("error writing headers: %w", err)
	}

	for _, result := range results {
		row := []string{
			result.User.PSUserID,
			result.User.Email,
			result.User.FirstName,
			result.User.LastName,
			result.QuintileLevel,
			strconv.Itoa(result.TotalInteractions),
			result.MeasurementType,
			result.SkillName,
			result.CreatedOn,
			result.StartedOn,
			boolToString(result.IsCurrentScore),
		}

		if err := writer.Write(row); err != nil {
			return fmt.Errorf("error writing row: %w", err)
		}
	}

	fmt.Printf("Report generated successfully: %s\n", outputFile)
	fmt.Printf("Total records: %d\n", len(results))

	return nil
}

func main() {
	if apiKey == "" {
		fmt.Println("Error: PLURALSIGHT_API_KEY environment variable not set.")
		fmt.Println("Please set it using: export PLURALSIGHT_API_KEY='your-api-key'")
		return
	}

	fmt.Println("Starting Pluralsight report generation...")
	fmt.Printf("Using API endpoint: %s\n", graphqlEndpoint)

	fmt.Println("\nFetching skill assessment results...")
	results, err := fetchSkillAssessmentResults()
	if err != nil {
		fmt.Printf("Error fetching skill assessment results: %v\n", err)
		return
	}

	if len(results) == 0 {
		fmt.Println("No skill assessment results found.")
		return
	}

	fmt.Println("\nGenerating CSV report...")
	timestamp := time.Now().Format("20060102_150405")
	outputFile := fmt.Sprintf("pluralsight_report_%s.csv", timestamp)

	if err := generateReport(results, outputFile); err != nil {
		fmt.Printf("Error generating report: %v\n", err)
		return
	}
}
