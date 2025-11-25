package exa

import "encoding/json"

const httpMethodPost = "POST"

type BoolOrObject[T any] struct {
	Bool   *bool
	Object *T
}

func BoolValue[T any](v bool) BoolOrObject[T] {
	return BoolOrObject[T]{Bool: &v}
}

func ObjectValue[T any](v T) BoolOrObject[T] {
	return BoolOrObject[T]{Object: &v}
}

func (b BoolOrObject[T]) MarshalJSON() ([]byte, error) {
	if b.Bool != nil {
		return json.Marshal(*b.Bool)
	}
	if b.Object != nil {
		return json.Marshal(b.Object)
	}
	return []byte("null"), nil
}

type StringOrList struct {
	Single *string
	List   []string
}

func StringValue(v string) StringOrList {
	return StringOrList{Single: &v}
}

func StringList(v []string) StringOrList {
	return StringOrList{List: v}
}

func (s StringOrList) MarshalJSON() ([]byte, error) {
	if s.Single != nil {
		return json.Marshal(*s.Single)
	}
	if len(s.List) > 0 {
		return json.Marshal(s.List)
	}
	return []byte("null"), nil
}

type TextOptions struct {
	MaxCharacters   *int  `json:"maxCharacters,omitempty"`
	IncludeHTMLTags *bool `json:"includeHtmlTags,omitempty"`
}

type ContextOptions struct {
	MaxCharacters *int `json:"maxCharacters,omitempty"`
}

type HighlightsRequest struct {
	NumSentences     *int   `json:"numSentences,omitempty"`
	HighlightsPerURL *int   `json:"highlightsPerUrl,omitempty"`
	Query            string `json:"query,omitempty"`
}

type SummaryRequest struct {
	Query  string      `json:"query,omitempty"`
	Schema interface{} `json:"schema,omitempty"`
}

type ExtrasRequest struct {
	Links      *int `json:"links,omitempty"`
	ImageLinks *int `json:"imageLinks,omitempty"`
}

type ContentsRequest struct {
	Text             BoolOrObject[TextOptions]    `json:"text,omitempty"`
	Highlights       *HighlightsRequest           `json:"highlights,omitempty"`
	Summary          *SummaryRequest              `json:"summary,omitempty"`
	Livecrawl        string                       `json:"livecrawl,omitempty"`
	LivecrawlTimeout *int                         `json:"livecrawlTimeout,omitempty"`
	Subpages         *int                         `json:"subpages,omitempty"`
	SubpageTarget    StringOrList                 `json:"subpageTarget,omitempty"`
	Extras           *ExtrasRequest               `json:"extras,omitempty"`
	Context          BoolOrObject[ContextOptions] `json:"context,omitempty"`
}

type ContentsRequestBody struct {
	URLs []string `json:"urls,omitempty"`
	IDs  []string `json:"ids,omitempty"`
	ContentsRequest
}

type ContentStatusError struct {
	Tag            string `json:"tag"`
	HTTPStatusCode int    `json:"httpStatusCode"`
}

type ContentStatus struct {
	ID     string              `json:"id"`
	Status string              `json:"status"`
	Error  *ContentStatusError `json:"error,omitempty"`
}

type SearchType string

const (
	SearchTypeNeural SearchType = "neural"
	SearchTypeFast   SearchType = "fast"
	SearchTypeAuto   SearchType = "auto"
	SearchTypeDeep   SearchType = "deep"
)

type LivecrawlMode string

const (
	LivecrawlNever     LivecrawlMode = "never"
	LivecrawlFallback  LivecrawlMode = "fallback"
	LivecrawlAlways    LivecrawlMode = "always"
	LivecrawlPreferred LivecrawlMode = "preferred"
)

type SearchRequest struct {
	Query              string                       `json:"query"`
	AdditionalQueries  []string                     `json:"additionalQueries,omitempty"`
	Type               SearchType                   `json:"type,omitempty"`
	Category           string                       `json:"category,omitempty"`
	UserLocation       string                       `json:"userLocation,omitempty"`
	NumResults         int                          `json:"numResults,omitempty"`
	IncludeDomains     []string                     `json:"includeDomains,omitempty"`
	ExcludeDomains     []string                     `json:"excludeDomains,omitempty"`
	StartCrawlDate     string                       `json:"startCrawlDate,omitempty"`
	EndCrawlDate       string                       `json:"endCrawlDate,omitempty"`
	StartPublishedDate string                       `json:"startPublishedDate,omitempty"`
	EndPublishedDate   string                       `json:"endPublishedDate,omitempty"`
	IncludeText        []string                     `json:"includeText,omitempty"`
	ExcludeText        []string                     `json:"excludeText,omitempty"`
	Context            BoolOrObject[ContextOptions] `json:"context,omitempty"`
	Moderation         *bool                        `json:"moderation,omitempty"`
	Contents           *ContentsRequest             `json:"contents,omitempty"`
}

type Result struct {
	Title         string `json:"title"`
	URL           string `json:"url"`
	PublishedDate string `json:"publishedDate"`
	Author        string `json:"author"`
	ID            string `json:"id"`
	Image         string `json:"image"`
	Favicon       string `json:"favicon"`
}

type ResultExtras struct {
	Links []string `json:"links"`
}

type ResultWithContent struct {
	Result
	Text            string              `json:"text"`
	Highlights      []string            `json:"highlights"`
	HighlightScores []float64           `json:"highlightScores"`
	Summary         string              `json:"summary"`
	Subpages        []ResultWithContent `json:"subpages"`
	Extras          *ResultExtras       `json:"extras"`
}

type CostBreakdown struct {
	Search           float64 `json:"search"`
	Contents         float64 `json:"contents"`
	NeuralSearch     float64 `json:"neuralSearch"`
	DeepSearch       float64 `json:"deepSearch"`
	ContentText      float64 `json:"contentText"`
	ContentHighlight float64 `json:"contentHighlight"`
	ContentSummary   float64 `json:"contentSummary"`
}

type CostDetail struct {
	Search    float64 `json:"search"`
	Contents  float64 `json:"contents"`
	Breakdown struct {
		NeuralSearch     float64 `json:"neuralSearch"`
		DeepSearch       float64 `json:"deepSearch"`
		ContentText      float64 `json:"contentText"`
		ContentHighlight float64 `json:"contentHighlight"`
		ContentSummary   float64 `json:"contentSummary"`
	} `json:"breakdown"`
}

type CostDollars struct {
	Total            float64      `json:"total"`
	BreakDown        []CostDetail `json:"breakDown"`
	PerRequestPrices struct {
		NeuralSearch_1_25_results     float64 `json:"neuralSearch_1_25_results"`
		NeuralSearch_26_100_results   float64 `json:"neuralSearch_26_100_results"`
		NeuralSearch_100_plus_results float64 `json:"neuralSearch_100_plus_results"`
		DeepSearch_1_25_results       float64 `json:"deepSearch_1_25_results"`
		DeepSearch_26_100_results     float64 `json:"deepSearch_26_100_results"`
	} `json:"perRequestPrices"`
	PerPagePrices struct {
		ContentText      float64 `json:"contentText"`
		ContentHighlight float64 `json:"contentHighlight"`
		ContentSummary   float64 `json:"contentSummary"`
	} `json:"perPagePrices"`
}

type SearchResponse struct {
	RequestID          string              `json:"requestId"`
	ResolvedSearchType string              `json:"resolvedSearchType"`
	Results            []ResultWithContent `json:"results"`
	SearchType         string              `json:"searchType"`
	Context            string              `json:"context"`
	CostDollars        *CostDollars        `json:"costDollars,omitempty"`
}

type ContentsResponse struct {
	RequestID   string              `json:"requestId"`
	Results     []ResultWithContent `json:"results"`
	Statuses    []ContentStatus     `json:"statuses,omitempty"`
	CostDollars *CostDollars        `json:"costDollars,omitempty"`
}

type SimilarRequest struct {
	URL            string           `json:"url,omitempty"`
	ID             string           `json:"id,omitempty"`
	Text           string           `json:"text,omitempty"`
	NumResults     int              `json:"numResults,omitempty"`
	IncludeDomains []string         `json:"includeDomains,omitempty"`
	ExcludeDomains []string         `json:"excludeDomains,omitempty"`
	Contents       *ContentsRequest `json:"contents,omitempty"`
}

type SimilarResponse struct {
	RequestID   string              `json:"requestId"`
	Results     []ResultWithContent `json:"results"`
	CostDollars *CostDollars        `json:"costDollars,omitempty"`
}

type AnswerRequest struct {
	Query      string           `json:"query"`
	Type       SearchType       `json:"type,omitempty"`
	NumResults int              `json:"numResults,omitempty"`
	Contents   *ContentsRequest `json:"contents,omitempty"`
}

type AnswerResponse struct {
	RequestID   string              `json:"requestId"`
	Answer      string              `json:"answer"`
	Results     []ResultWithContent `json:"results,omitempty"`
	Citations   []Result            `json:"citations,omitempty"`
	CostDollars *CostDollars        `json:"costDollars,omitempty"`
}
