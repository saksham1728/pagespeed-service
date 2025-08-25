package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

// Response structures matching PageSpeed Insights API with flexible types
type PageSpeedResponse struct {
	CaptchaResult           string             `json:"captchaResult,omitempty"`
	Kind                    string             `json:"kind"`
	ID                      string             `json:"id"`
	LoadingExperience       *LoadingExperience `json:"loadingExperience,omitempty"`
	OriginLoadingExperience *LoadingExperience `json:"originLoadingExperience,omitempty"`
	LighthouseResult        LighthouseResult   `json:"lighthouseResult"`
	AnalysisUTCTimestamp    string             `json:"analysisUTCTimestamp"`
}

type LoadingExperience struct {
	ID              string                 `json:"id"`
	Metrics         map[string]interface{} `json:"metrics"`
	OverallCategory string                 `json:"overall_category"`
	InitialURL      string                 `json:"initial_url"`
}

type LighthouseResult struct {
	RequestedURL       string                  `json:"requestedUrl"`
	FinalURL           string                  `json:"finalUrl"`
	LighthouseVersion  string                  `json:"lighthouseVersion"`
	UserAgent          string                  `json:"userAgent"`
	FetchTime          string                  `json:"fetchTime"`
	Environment        Environment             `json:"environment"`
	RunWarnings        []interface{}           `json:"runWarnings"`
	ConfigSettings     ConfigSettings          `json:"configSettings"`
	Categories         Categories              `json:"categories"`
	CategoryGroups     map[string]interface{}  `json:"categoryGroups"`
	Timing             map[string]interface{}  `json:"timing"`
	I18n               map[string]interface{}  `json:"i18n"`
	Entities           []interface{}           `json:"entities,omitempty"`
	FullPageScreenshot *map[string]interface{} `json:"fullPageScreenshot,omitempty"`
	Audits             map[string]Audit        `json:"audits"`
	StackPacks         []interface{}           `json:"stackPacks,omitempty"`
}

type Environment struct {
	NetworkUserAgent string      `json:"networkUserAgent"`
	HostUserAgent    string      `json:"hostUserAgent"`
	BenchmarkIndex   interface{} `json:"benchmarkIndex"` // Can be int or float
}

type ConfigSettings struct {
	EmulatedFormFactor     string      `json:"emulatedFormFactor"`
	FormFactor             string      `json:"formFactor"`
	Locale                 string      `json:"locale"`
	OnlyCategories         []string    `json:"onlyCategories"`
	Channel                string      `json:"channel"`
	ThrottlingMethod       string      `json:"throttlingMethod,omitempty"`
	ScreenEmulation        interface{} `json:"screenEmulation,omitempty"`
	EmulatedUserAgent      string      `json:"emulatedUserAgent,omitempty"`
	DisableStorageReset    bool        `json:"disableStorageReset,omitempty"`
	MaxWaitForFcp          interface{} `json:"maxWaitForFcp,omitempty"`
	MaxWaitForLoad         interface{} `json:"maxWaitForLoad,omitempty"`
	SkipAudits             []string    `json:"skipAudits,omitempty"`
	OnlyAudits             []string    `json:"onlyAudits,omitempty"`
	Plugins                []string    `json:"plugins,omitempty"`
	PrecomputedLanternData interface{} `json:"precomputedLanternData,omitempty"`
}

type Categories struct {
	Performance   *Category `json:"performance,omitempty"`
	Accessibility *Category `json:"accessibility,omitempty"`
	BestPractices *Category `json:"best-practices,omitempty"`
	SEO           *Category `json:"seo,omitempty"`
	PWA           *Category `json:"pwa,omitempty"`
}

type Category struct {
	ID                string      `json:"id"`
	Title             string      `json:"title"`
	Score             interface{} `json:"score"` // Can be null, float, or int
	Description       string      `json:"description,omitempty"`
	ManualDescription string      `json:"manualDescription,omitempty"`
	AuditRefs         []AuditRef  `json:"auditRefs"`
	SupportedModes    []string    `json:"supportedModes,omitempty"`
}

type AuditRef struct {
	ID             string      `json:"id"`
	Weight         interface{} `json:"weight"` // Can be int or float
	Group          string      `json:"group,omitempty"`
	Acronym        string      `json:"acronym,omitempty"`
	RelevantAudits []string    `json:"relevantAudits,omitempty"`
}

type Audit struct {
	ID               string                  `json:"id"`
	Title            string                  `json:"title"`
	Description      string                  `json:"description"`
	Score            interface{}             `json:"score"` // Can be null, float, or int
	ScoreDisplayMode string                  `json:"scoreDisplayMode"`
	NumericValue     interface{}             `json:"numericValue,omitempty"` // Can be int or float
	NumericUnit      string                  `json:"numericUnit,omitempty"`
	DisplayValue     string                  `json:"displayValue,omitempty"`
	Explanation      string                  `json:"explanation,omitempty"`
	ErrorMessage     string                  `json:"errorMessage,omitempty"`
	Warnings         []interface{}           `json:"warnings,omitempty"`
	Details          *AuditDetails           `json:"details,omitempty"`
	MetricSavings    *map[string]interface{} `json:"metricSavings,omitempty"`
	GuidanceLevel    interface{}             `json:"guidanceLevel,omitempty"`
}

type AuditDetails struct {
	Type                string                  `json:"type"`
	Headings            []interface{}           `json:"headings,omitempty"`
	Items               interface{}             `json:"items,omitempty"` // Can be array or object
	Summary             *map[string]interface{} `json:"summary,omitempty"`
	DebugData           *map[string]interface{} `json:"debugData,omitempty"`
	OverallSavingsMs    interface{}             `json:"overallSavingsMs,omitempty"`
	OverallSavingsBytes interface{}             `json:"overallSavingsBytes,omitempty"`
	SortedBy            []string                `json:"sortedBy,omitempty"`
	SkipSumming         []string                `json:"skipSumming,omitempty"`
	Scale               interface{}             `json:"scale,omitempty"`
	Data                interface{}             `json:"data,omitempty"`
	Screenshot          interface{}             `json:"screenshot,omitempty"`
	Nodes               interface{}             `json:"nodes,omitempty"`
}

// Simplified response for easier consumption
type SimplePageSpeedResponse struct {
	URL               string                 `json:"url"`
	Strategy          string                 `json:"strategy"`
	Timestamp         string                 `json:"timestamp"`
	Scores            map[string]int         `json:"scores"`
	Metrics           map[string]interface{} `json:"metrics"`
	Opportunities     []Opportunity          `json:"opportunities"`
	Diagnostics       []Diagnostic           `json:"diagnostics"`
	PassedAudits      []string               `json:"passedAudits"`
	LoadingExperience *LoadingExperience     `json:"loadingExperience,omitempty"`
	Categories        *Categories            `json:"categories,omitempty"`
}

type Opportunity struct {
	ID           string      `json:"id"`
	Title        string      `json:"title"`
	Description  string      `json:"description"`
	Score        interface{} `json:"score"`
	DisplayValue string      `json:"displayValue"`
	NumericValue interface{} `json:"numericValue"`
	NumericUnit  string      `json:"numericUnit"`
	Details      interface{} `json:"details,omitempty"`
}

type Diagnostic struct {
	ID           string      `json:"id"`
	Title        string      `json:"title"`
	Description  string      `json:"description"`
	Score        interface{} `json:"score"`
	DisplayValue string      `json:"displayValue"`
	NumericValue interface{} `json:"numericValue"`
	NumericUnit  string      `json:"numericUnit"`
	Details      interface{} `json:"details,omitempty"`
}

type PageSpeedService struct {
	APIKey string
	client *http.Client
}

type AnalysisRequest struct {
	URL      string `json:"url" binding:"required"`
	Strategy string `json:"strategy,omitempty"` // mobile or desktop
}

func NewPageSpeedService(apiKey string) *PageSpeedService {
	return &PageSpeedService{
		APIKey: apiKey,
		client: &http.Client{
			Timeout: 120 * time.Second, // Increased timeout for slower sites
		},
	}
}

func (ps *PageSpeedService) AnalyzeURL(targetURL, strategy string) (*PageSpeedResponse, error) {
	baseURL := "https://www.googleapis.com/pagespeedonline/v5/runPagespeed"

	params := url.Values{}
	params.Add("url", targetURL)
	if strategy != "" {
		params.Add("strategy", strategy)
	} else {
		params.Add("strategy", "mobile") // default to mobile
	}

	// Add categories to get all scores
	params.Add("category", "PERFORMANCE")
	params.Add("category", "ACCESSIBILITY")
	params.Add("category", "BEST_PRACTICES")
	params.Add("category", "SEO")

	if ps.APIKey != "" {
		params.Add("key", ps.APIKey)
	}

	finalURL := fmt.Sprintf("%s?%s", baseURL, params.Encode())

	log.Printf("Making request to PageSpeed API for URL: %s (strategy: %s)", targetURL, strategy)

	resp, err := ps.client.Get(finalURL)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		log.Printf("API request failed with status %d: %s", resp.StatusCode, string(body))
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	var result PageSpeedResponse
	if err := json.Unmarshal(body, &result); err != nil {
		log.Printf("Failed to parse response: %v", err)
		log.Printf("Response body (first 500 chars): %s", string(body[:min(500, len(body))]))
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	log.Printf("Successfully analyzed URL: %s", targetURL)
	return &result, nil
}

// Helper function to safely convert interface{} to float64
func toFloat64(val interface{}) float64 {
	switch v := val.(type) {
	case float64:
		return v
	case float32:
		return float64(v)
	case int:
		return float64(v)
	case int64:
		return float64(v)
	case nil:
		return 0
	default:
		return 0
	}
}

// Helper function to safely convert interface{} to int
func toInt(val interface{}) int {
	return int(toFloat64(val))
}

func (ps *PageSpeedService) convertToSimpleResponse(psr *PageSpeedResponse, strategy string) *SimplePageSpeedResponse {
	simple := &SimplePageSpeedResponse{
		URL:               psr.ID,
		Strategy:          strategy,
		Timestamp:         psr.AnalysisUTCTimestamp,
		Scores:            make(map[string]int),
		Metrics:           make(map[string]interface{}),
		LoadingExperience: psr.LoadingExperience,
		Categories:        &psr.LighthouseResult.Categories,
	}

	// Extract scores safely
	lr := psr.LighthouseResult
	if lr.Categories.Performance != nil && lr.Categories.Performance.Score != nil {
		simple.Scores["performance"] = int(toFloat64(lr.Categories.Performance.Score) * 100)
	}
	if lr.Categories.Accessibility != nil && lr.Categories.Accessibility.Score != nil {
		simple.Scores["accessibility"] = int(toFloat64(lr.Categories.Accessibility.Score) * 100)
	}
	if lr.Categories.BestPractices != nil && lr.Categories.BestPractices.Score != nil {
		simple.Scores["bestPractices"] = int(toFloat64(lr.Categories.BestPractices.Score) * 100)
	}
	if lr.Categories.SEO != nil && lr.Categories.SEO.Score != nil {
		simple.Scores["seo"] = int(toFloat64(lr.Categories.SEO.Score) * 100)
	}

	// Extract key metrics
	metrics := map[string]string{
		"first-contentful-paint":   "FCP",
		"largest-contentful-paint": "LCP",
		"total-blocking-time":      "TBT",
		"cumulative-layout-shift":  "CLS",
		"speed-index":              "SI",
		"interactive":              "TTI",
		"first-meaningful-paint":   "FMP",
		"max-potential-fid":        "Max Potential FID",
	}

	for auditKey, metricName := range metrics {
		if audit, exists := lr.Audits[auditKey]; exists {
			metricInfo := map[string]interface{}{
				"title":        audit.Title,
				"displayValue": audit.DisplayValue,
				"description":  audit.Description,
			}
			if audit.NumericValue != nil {
				metricInfo["numericValue"] = toFloat64(audit.NumericValue)
			}
			if audit.NumericUnit != "" {
				metricInfo["unit"] = audit.NumericUnit
			}
			if audit.Score != nil {
				metricInfo["score"] = toFloat64(audit.Score)
			}
			simple.Metrics[metricName] = metricInfo
		}
	}

	// Extract opportunities (performance improvements)
	opportunityAudits := []string{
		"render-blocking-resources", "unused-css-rules", "unused-javascript",
		"modern-image-formats", "offscreen-images", "unminified-css",
		"unminified-javascript", "efficient-animated-content", "duplicated-javascript",
		"legacy-javascript", "preload-lcp-image", "total-byte-weight",
		"uses-optimized-images", "uses-webp-images", "uses-text-compression",
		"redirects", "uses-rel-preconnect", "font-display", "third-party-summary",
	}

	for _, auditKey := range opportunityAudits {
		if audit, exists := lr.Audits[auditKey]; exists {
			score := toFloat64(audit.Score)
			if audit.Score != nil && score < 1.0 {
				opp := Opportunity{
					ID:           audit.ID,
					Title:        audit.Title,
					Description:  audit.Description,
					Score:        audit.Score,
					DisplayValue: audit.DisplayValue,
					NumericValue: audit.NumericValue,
					NumericUnit:  audit.NumericUnit,
					Details:      audit.Details,
				}
				simple.Opportunities = append(simple.Opportunities, opp)
			}
		}
	}

	// Extract diagnostics
	diagnosticAudits := []string{
		"dom-size", "critical-request-chains", "mainthread-work-breakdown",
		"bootup-time", "uses-long-cache-ttl", "font-display", "network-requests",
		"network-rtt", "network-server-latency", "main-thread-tasks",
		"diagnostics", "metrics", "screenshot-thumbnails", "final-screenshot",
	}

	for _, auditKey := range diagnosticAudits {
		if audit, exists := lr.Audits[auditKey]; exists {
			diag := Diagnostic{
				ID:           audit.ID,
				Title:        audit.Title,
				Description:  audit.Description,
				Score:        audit.Score,
				DisplayValue: audit.DisplayValue,
				NumericValue: audit.NumericValue,
				NumericUnit:  audit.NumericUnit,
				Details:      audit.Details,
			}
			simple.Diagnostics = append(simple.Diagnostics, diag)
		}
	}

	// Extract passed audits
	for auditKey, audit := range lr.Audits {
		if audit.Score != nil && toFloat64(audit.Score) == 1.0 {
			simple.PassedAudits = append(simple.PassedAudits, auditKey)
		}
	}

	return simple
}

// Helper function for min
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func main() {
	// Get API key from environment variable
	apiKey := os.Getenv("PAGESPEED_API_KEY")

	service := NewPageSpeedService(apiKey)

	// Set Gin to release mode for production
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	// Add CORS middleware
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "healthy",
			"service": "PageSpeed Insights API Service",
			"version": "1.0.0",
			"apiKey":  apiKey != "",
		})
	})

	// Main analysis endpoint
	r.POST("/analyze", func(c *gin.Context) {
		var req AnalysisRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Invalid request format",
				"details": err.Error(),
			})
			return
		}

		// Validate URL format
		if _, err := url.ParseRequestURI(req.URL); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Invalid URL format",
				"details": err.Error(),
			})
			return
		}

		// Set default strategy if not provided
		if req.Strategy == "" {
			req.Strategy = "mobile"
		}

		// Validate strategy
		if req.Strategy != "mobile" && req.Strategy != "desktop" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid strategy. Must be 'mobile' or 'desktop'",
			})
			return
		}

		// Perform analysis
		result, err := service.AnalyzeURL(req.URL, req.Strategy)
		if err != nil {
			log.Printf("Analysis failed for URL %s: %v", req.URL, err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "Failed to analyze URL",
				"details": err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, result)
	})

	// Simplified analysis endpoint
	r.POST("/analyze/simple", func(c *gin.Context) {
		var req AnalysisRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Invalid request format",
				"details": err.Error(),
			})
			return
		}

		// Validate URL format
		if _, err := url.ParseRequestURI(req.URL); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Invalid URL format",
				"details": err.Error(),
			})
			return
		}

		// Set default strategy if not provided
		if req.Strategy == "" {
			req.Strategy = "mobile"
		}

		// Validate strategy
		if req.Strategy != "mobile" && req.Strategy != "desktop" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid strategy. Must be 'mobile' or 'desktop'",
			})
			return
		}

		// Perform analysis
		result, err := service.AnalyzeURL(req.URL, req.Strategy)
		if err != nil {
			log.Printf("Analysis failed for URL %s: %v", req.URL, err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "Failed to analyze URL",
				"details": err.Error(),
			})
			return
		}

		// Convert to simplified response
		simpleResult := service.convertToSimpleResponse(result, req.Strategy)
		c.JSON(http.StatusOK, simpleResult)
	})

	// GET endpoint for quick testing
	r.GET("/analyze", func(c *gin.Context) {
		targetURL := c.Query("url")
		strategy := c.DefaultQuery("strategy", "mobile")

		if targetURL == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "URL parameter is required",
			})
			return
		}

		// Validate URL format
		if _, err := url.ParseRequestURI(targetURL); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Invalid URL format",
				"details": err.Error(),
			})
			return
		}

		// Validate strategy
		if strategy != "mobile" && strategy != "desktop" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid strategy. Must be 'mobile' or 'desktop'",
			})
			return
		}

		// Perform analysis
		result, err := service.AnalyzeURL(targetURL, strategy)
		if err != nil {
			log.Printf("Analysis failed for URL %s: %v", targetURL, err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "Failed to analyze URL",
				"details": err.Error(),
			})
			return
		}

		// Convert to simplified response for GET requests
		simpleResult := service.convertToSimpleResponse(result, strategy)
		c.JSON(http.StatusOK, simpleResult)
	})

	// Get port from environment variable or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting PageSpeed Insights service on port %s", port)
	if apiKey == "" {
		log.Println("WARNING: No API key provided. Service will use public quota limits.")
	} else {
		log.Println("API key configured. Using authenticated quota limits.")
	}

	log.Fatal(r.Run(":" + port))
}
