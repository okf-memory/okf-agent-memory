package okf

import (
	"slices"
	"testing"
)

func TestTokenizeCJK(t *testing.T) {
	tests := []struct {
		name  string
		input string
		doc   []string
		query []string
	}{
		{"latin unchanged", "Search-Engine v2", []string{"search", "engine", "v2"}, []string{"search", "engine", "v2"}},
		{"cyrillic unchanged", "Тензорная модель", []string{"тензорная", "модель"}, []string{"тензорная", "модель"}},
		{"hangul unchanged", "검색 엔진", []string{"검색", "엔진"}, []string{"검색", "엔진"}},
		{"single han character", "搜", []string{"搜"}, []string{"搜"}},
		{"two han characters", "搜尋", []string{"搜", "尋", "搜尋"}, []string{"搜尋"}},
		{"han run", "逐字稿", []string{"逐", "字", "稿", "逐字", "字稿"}, []string{"逐字", "字稿"}},
		{"cjk punctuation splits runs", "搜尋，寫入。", []string{"搜", "尋", "搜尋", "寫", "入", "寫入"}, []string{"搜尋", "寫入"}},
		{"mixed scripts", "OKF知識v2", []string{"okf", "知", "識", "知識", "v2"}, []string{"okf", "知識", "v2"}},
		{"kana with prolonged sound mark", "サーバ", []string{"サ", "ー", "バ", "サー", "ーバ"}, []string{"サー", "ーバ"}},
		{"supplementary plane han", "𠮷野", []string{"𠮷", "野", "𠮷野"}, []string{"𠮷野"}},
		{"empty", "", nil, nil},
		{"punctuation only", "，。！", nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tokenize(tt.input); !slices.Equal(got, tt.doc) {
				t.Errorf("tokenize(%q) = %q, want %q", tt.input, got, tt.doc)
			}
			if got := tokenizeQuery(tt.input); !slices.Equal(got, tt.query) {
				t.Errorf("tokenizeQuery(%q) = %q, want %q", tt.input, got, tt.query)
			}
		})
	}
}
