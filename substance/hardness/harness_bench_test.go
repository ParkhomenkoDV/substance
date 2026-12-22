package hardness

import (
	"encoding/json"
	"testing"
)

// Пересчет значения во все шкалы, когда интерполяторы уже посмтроены.
func BenchmarkHardness(b *testing.B) {
	_ = Hardness(HB, 229)

	b.ReportAllocs()
	for b.Loop() {
		_ = Hardness(HB, 229)
	}
}

// Стоимость разбора таблицы.
func BenchmarkUnmarshalTable(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		var table = make([]hardness, 0, 400)
		if err := json.Unmarshal(embeddedHardnessJSON, &table); err != nil {
			b.Fatal(err)
		}
	}
}
