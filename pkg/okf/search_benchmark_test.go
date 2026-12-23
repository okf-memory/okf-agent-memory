package okf_test

import (
	"fmt"
	"testing"

	"github.com/okf-memory/okf-agent-memory/pkg/okf"
)

func BenchmarkSearchUnicode(b *testing.B) {
	concepts := make(map[string]*okf.Concept, 100)
	for i := 0; i < 100; i++ {
		id := fmt.Sprintf("research/concept-%03d", i)
		concepts[id] = &okf.Concept{
			ID:          id,
			Title:       fmt.Sprintf("Тензорная модель %d", i),
			Description: "Sparse reconstruction and dynamic systems analysis",
			Body:        "Low-rank tensor decomposition for scientific machine learning.",
		}
	}
	bundle := &okf.Bundle{Concepts: concepts}

	for b.Loop() {
		bundle.Search("тензорная reconstruction", 5)
	}
}

func BenchmarkSearchCJK(b *testing.B) {
	concepts := make(map[string]*okf.Concept, 100)
	for i := 0; i < 100; i++ {
		id := fmt.Sprintf("research/concept-%03d", i)
		concepts[id] = &okf.Concept{
			ID:          id,
			Title:       fmt.Sprintf("知識整理方法 %d", i),
			Description: "先搜尋再寫入，以索引導覽並用連結串接。",
			Body:        "寫入前先搜尋；更新優先於新增，被取代的做法移到歷史背景。",
		}
	}
	bundle := &okf.Bundle{Concepts: concepts}

	for b.Loop() {
		bundle.Search("如何整理知識", 5)
	}
}
