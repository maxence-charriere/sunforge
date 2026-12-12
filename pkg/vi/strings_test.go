package vi

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPluralize(t *testing.T) {
	tests := []struct {
		word     string
		count    int
		expected string
	}{
		{"", 2, ""},
		{"cHiLd", 1, "cHiLd"},
		{"cat", 0, "cats"},
		{"Cat", 2, "Cats"},
		{"CAT", 2, "CATS"},
		{"Box", 2, "Boxes"},
		{"BOX", 2, "BOXES"},
		{"Boy", 2, "Boys"},
		{"BOY", 2, "BOYS"},
		{"City", 2, "Cities"},
		{"CITY", 2, "CITIES"},
		{"Leaf", 2, "Leaves"},
		{"LEAF", 2, "LEAVES"},
		{"Knife", 2, "Knives"},
		{"KNIFE", 2, "KNIVES"},
		{"child", 2, "children"},
		{"Child", 2, "Children"},
		{"CHILD", 2, "CHILDREN"},
		{"Mouse", 2, "Mice"},
		{"MOUSE", 2, "MICE"},
		{"Cactus", 2, "Cacti"},
		{"CACTUS", 2, "CACTI"},
		{"Criterion", 2, "Criteria"},
		{"CRITERION", 2, "CRITERIA"},
		{"Sheep", 2, "Sheep"},
		{"SHEEP", 2, "SHEEP"},
		{"sHeEp", 2, "sHeEp"},
		{"iPhone", 2, "iPhones"},
		{"cHiLd", 2, "cHiLdren"},
		{"Éclair", 2, "Éclairs"},
		{"ÉCLAIR", 2, "ÉCLAIRS"},
	}

	for _, test := range tests {
		t.Run(test.word, func(t *testing.T) {
			require.Equal(t, test.expected, Pluralize(test.word, test.count))
		})
	}
}
