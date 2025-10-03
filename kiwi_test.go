package main

import (
	"testing"

	kiwigo "github.com/codingpot/kiwigo"
	"github.com/stretchr/testify/assert"
)

func TestAnalyze(t *testing.T) {
	_, output, err := AnalyzeHandler(nil, nil, &Input{
		Text: "안녕하세요",
	})
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, &Output{
		Matches: map[kiwigo.POSType][]string{
			"EF":  {"세요"},
			"NNG": {"안녕"},
			"XSA": {"하"},
		},
	}, output)

	_, output, err = AnalyzeHandler(nil, nil, &Input{
		Text: "안녕하세요",
		Pos: []kiwigo.POSType{
			"NNG",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, &Output{
		Matches: map[kiwigo.POSType][]string{
			"NNG": {"안녕"},
		},
	}, output)
}

func TestSimilarity(t *testing.T) {
	_, output, err := SimilarityHandler(nil, nil, &Input{
		Text:  "오늘 날씨가 좋습니다.",
		Text2: "날씨가 정말 좋네요.",
	})
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, float32(0.6666667), *output.Score)

	_, output, err = SimilarityHandler(nil, nil, &Input{
		Text:  "오늘 날씨가 좋습니다.",
		Text2: "날씨가 정말 좋네요.",
		Pos: []kiwigo.POSType{
			"NNG",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, float32(0.70710677), *output.Score)
}
