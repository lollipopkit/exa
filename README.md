# Exa Go SDK

Go SDK for the [Exa API](https://docs.exa.ai/reference/openapi-spec) (search, contents, similar, answer).


## Usage

```go
import (
    "context"
    "github.com/lollipopkit/exa"
)

ctx := context.Background()
c, err := exa.NewClient("YOUR_EXA_API_KEY")
if err != nil { /* handle */ }

// Search with contents
resp, err := c.Search(ctx, exa.SearchRequest{
    Query:   "Latest research in LLMs",
    Contents: &exa.ContentsRequest{Text: exa.BoolValue[exa.TextOptions](true)},
})

// Contents for specific URLs
contents, _ := c.Contents(ctx, exa.ContentsRequestBody{
    URLs: []string{"https://example.com"},
    ContentsRequest: exa.ContentsRequest{Text: exa.BoolValue[exa.TextOptions](true)},
})

// Find similar links
similar, _ := c.FindSimilar(ctx, exa.SimilarRequest{URL: "https://example.com"})

// Ask for an answer with citations
answer, _ := c.Answer(ctx, exa.AnswerRequest{Query: "What is Exa?"})
```


## CLI

- [Doc](./CLI.md)
- Installation
  - [Release page](https://github.com/lollipopkit/exa/releases)
  - `go install github.com/lollipopkit/exa/cmd/cli@latest`
