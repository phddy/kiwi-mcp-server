package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"slices"

	kiwigo "github.com/codingpot/kiwigo"
	"github.com/google/jsonschema-go/jsonschema"
	"github.com/joho/godotenv"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var (
	posSchema = &jsonschema.Schema{
		Type: "string",
		Enum: []any{
			/* 체언(N) */ "NNG", "NNP", "NNB", "NR", "NP",
			/* 용언(V) */ "VV", "VA", "VX", "VCP", "VCN",
			/* 관형사 */ "MM",
			/* 부사(MA) */ "MAG", "MAJ",
			/* 감탄사 */ "IC",
			/* 조사(J) */ "JKS", "JKC", "JKG", "JKO", "JKB", "JKV", "JKQ", "JX", "JC",
			/* 어미(E) */ "EP", "EF", "EC", "ETN", "ETM",
			/* 접두사 */ "XPN",
			/* 접미사(XS) */ "XSN", "XSV", "XSA", "XSM",
			/* 어근 */ "XR",
			/* 부호, 외국어, 특수문자(S) */ "SF", "SP", "SS", "SSO", "SSC", "SE", "SO", "SW", "SL", "SH", "SN", "SB",
			/* 분석불능 */ "UN",
			/* 웹(W) */ "W_URL", "W_EMAIL", "W_HASHTAG", "W_MENTION", "W_SERIAL", "W_EMOJI",
			/* 기타 */ "Z_CODA", "Z_SIOT", "USER0", "USER1", "USER2", "USER3", "USER4",
		},
		Examples: []any{"NNG", "VV", "VA"},
	}
	kw *kiwigo.Kiwi
)

func init() {
	var (
		rootPath, _   = ProjectRootPath()
		_             = godotenv.Load(fmt.Sprintf("%s/.env", rootPath))
		kiwiModelPath = os.Getenv("KIWI_MODEL_PATH")
	)

	kw = kiwigo.New(kiwiModelPath, 1, kiwigo.KIWI_BUILD_LOAD_DEFAULT_DICT)
}

func AnalyzeDefinition() *mcp.Tool {
	return &mcp.Tool{
		Name:        "analyze",
		Description: "한국어 텍스트의 형태소를 분석합니다",
		InputSchema: &jsonschema.Schema{
			Type: "object",
			Properties: map[string]*jsonschema.Schema{
				"text": {
					Type:        "string",
					Description: "분석할 한국어 텍스트",
					Examples: []any{
						"안녕하세요. 오늘 날씨가 좋네요.",
					},
				},
				//"top_n": {
				//	Type:        "integer",
				//	Description: "",
				//	Examples: []any{
				//		10,
				//	},
				//},
				//				"option": {
				//					Type: "integer",
				//					Description: fmt.Sprintf(`전달할 수 있는 옵션입니다.
				//KIWI_MATCH_URL: %d
				//KIWI_MATCH_EMAIL: %d
				//KIWI_MATCH_HASHTAG: %d
				//KIWI_MATCH_MENTION: %d
				//KIWI_MATCH_ALL: %d
				//KIWI_MATCH_NORMALIZE_CODA: %d
				//KIWI_MATCH_ALL_WITH_NORMALIZING: %d`,
				//						kiwigo.KIWI_MATCH_URL,
				//						kiwigo.KIWI_MATCH_EMAIL,
				//						kiwigo.KIWI_MATCH_HASHTAG,
				//						kiwigo.KIWI_MATCH_MENTION,
				//						kiwigo.KIWI_MATCH_ALL,
				//						kiwigo.KIWI_MATCH_NORMALIZE_CODA,
				//						kiwigo.KIWI_MATCH_ALL_WITH_NORMALIZING),
				//					Enum: []any{
				//						kiwigo.KIWI_MATCH_URL,
				//						kiwigo.KIWI_MATCH_EMAIL,
				//						kiwigo.KIWI_MATCH_HASHTAG,
				//						kiwigo.KIWI_MATCH_MENTION,
				//						kiwigo.KIWI_MATCH_ALL,
				//						kiwigo.KIWI_MATCH_NORMALIZE_CODA,
				//						kiwigo.KIWI_MATCH_ALL_WITH_NORMALIZING,
				//					},
				//				},
				"pos": {
					Type:        "array",
					Description: "필터링할 품사 태그. 해당 품사만 결과에 포함됩니다.",
					Items:       posSchema,
				},
			},
			Required: []string{"text"},
		},
	}
}

func SimilarityDefinition() *mcp.Tool {
	return &mcp.Tool{
		Name:        "similarity",
		Description: "텍스트 유사도를 측정합니다.",
		InputSchema: &jsonschema.Schema{
			Type: "object",
			Properties: map[string]*jsonschema.Schema{
				"text": {
					Type:        "string",
					Description: "첫 번째 비교할 텍스트",
					Examples: []any{
						"오늘 날씨가 좋습니다",
					},
				},
				"text2": {
					Type:        "string",
					Description: "두 번째 비교할 텍스트",
					Examples: []any{
						"날씨가 정말 좋네요",
					},
				},
				"pos": {
					Type:        "array",
					Description: "필터링할 품사 태그. 해당 품사만 결과에 포함됩니다.",
					Items:       posSchema,
				},
			},
			Required: []string{"text", "text2"},
		},
	}
}

type Input struct {
	Text  string `json:"text"`
	Text2 string `json:"text2,omitempty"`
	//TopN  int              `json:"top_n"`
	Pos []kiwigo.POSType `json:"pos"`
}

type Output struct {
	Matches map[kiwigo.POSType][]string `json:"matches,omitempty"`
	Score   *float32                    `json:"score,omitempty"`
}

func (o *Output) AddToken(token *kiwigo.TokenInfo) {
	if _, ok := o.Matches[token.Tag]; !ok {
		o.Matches[token.Tag] = make([]string, 0)
	}
	o.Matches[token.Tag] = append(o.Matches[token.Tag], token.Form)
}

func (o *Output) MatchResult() *mcp.CallToolResult {
	var res = &mcp.CallToolResult{}

	for k, v := range o.Matches {
		b, _ := json.Marshal(v)
		res.Content = append(res.Content, &mcp.TextContent{
			Text: fmt.Sprintf("%s: %s", k, b),
		})
	}

	return res
}

func AnalyzeHandler(_ context.Context, _ *mcp.CallToolRequest, input *Input) (*mcp.CallToolResult, *Output, error) {
	results, err := kw.Analyze(input.Text, 1, kiwigo.KIWI_MATCH_ALL)
	if err != nil {
		return nil, nil, err
	}

	var (
		output = &Output{
			Matches: make(map[kiwigo.POSType][]string),
		}
		hasPosFilter = len(input.Pos) > 0
	)

	for _, result := range results {
		for _, token := range result.Tokens {
			if !hasPosFilter || slices.Contains(input.Pos, token.Tag) {
				output.AddToken(&token)
			}
		}
	}

	return output.MatchResult(), output, nil
}

func SimilarityHandler(_ context.Context, _ *mcp.CallToolRequest, input *Input) (*mcp.CallToolResult, *Output, error) {
	var (
		err        error
		magnitude1 = 0.0
		magnitude2 = 0.0
		dotProduct = 0.0
		textCount  map[string]int
		textCount2 map[string]int
	)

	if textCount, err = wordByPosCount(input.Text, input.Pos); err != nil {
		return nil, nil, err
	}
	if textCount2, err = wordByPosCount(input.Text2, input.Pos); err != nil {
		return nil, nil, err
	}

	for word, count1 := range textCount {
		if count2, exists := textCount2[word]; exists {
			dotProduct += float64(count1 * count2)
		}
	}

	for _, count := range textCount {
		magnitude1 += float64(count * count)
	}
	magnitude1 = math.Sqrt(magnitude1)

	for _, count := range textCount2 {
		magnitude2 += float64(count * count)
	}
	magnitude2 = math.Sqrt(magnitude2)

	score := float32(dotProduct / (magnitude1 * magnitude2))
	output := &Output{
		Score: &score,
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: fmt.Sprintf("Score: %g", *output.Score),
			},
		},
	}, output, nil
}

func wordByPosCount(text string, pos []kiwigo.POSType) (map[string]int, error) {
	results, err := kw.Analyze(text, 1, kiwigo.KIWI_MATCH_ALL)
	if err != nil {
		return nil, err
	}

	var (
		count        = make(map[string]int)
		hasPosFilter = len(pos) > 0
	)

	for _, result := range results {
		for _, token := range result.Tokens {
			if !hasPosFilter || slices.Contains(pos, token.Tag) {
				count[token.Form]++
			}
		}
	}

	return count, nil
}
