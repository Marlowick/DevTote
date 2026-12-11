package tool

import "testing"

func TestCategoryRankKeepsPaletteOrder(t *testing.T) {
	order := []Category{CategoryTools, CategoryEditor, CategoryCompare, CategoryNotes, CategoryApplication}
	for i := 1; i < len(order); i++ {
		if order[i-1].Rank() >= order[i].Rank() {
			t.Fatalf("%s rank %d is not before %s rank %d",
				order[i-1], order[i-1].Rank(), order[i], order[i].Rank())
		}
	}
	if Category("custom").Rank() <= CategoryApplication.Rank() {
		t.Fatal("a custom category must sort after the application commands")
	}
}
