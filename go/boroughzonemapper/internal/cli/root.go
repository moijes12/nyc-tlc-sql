package cli

import (
	"fmt"
	"sort"
	"strconv"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
	"github.com/moijes12/nyc-tlc-sql/go/boroughzonemapper/internal/mapper"
	"github.com/spf13/cobra"
)

var sortByCount bool

var rootCmd = &cobra.Command{
	Use:   "boroughzonemapper <file.csv>",
	Short: "Counts the zones per borough in the NYC Taxi Zone Lookup CSV",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		filePath := args[0]

		// Call the mapper to get the map of boroughs against their zone count
		boroughZoneCountMap, err := mapper.GetBoroughZoneCountMap(filePath)
		if err != nil {
			return err
		}

		// Render the output in a styled table
		printStyledTable(filePath, boroughZoneCountMap, sortByCount)
		return nil
	},
}

func init() {
	rootCmd.Flags().BoolVarP(&sortByCount, "sort", "s", false, "Sort output by highest count")
}

func Execute() error {
	return rootCmd.Execute()
}

func printStyledTable(filePath string, boroughZoneCountMap map[string]int, byCount bool) {
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FAFAFA")).
		Background(lipgloss.Color("#7D56F4")).
		Padding(0, 1).
		MarginBottom(1)

	headerStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#7D56F4")).
		Padding(0, 1)

	cellStyle := lipgloss.NewStyle().
		Padding(0, 1)

	type kv struct {
		Key   string
		Value int
	}
	var items []kv
	total := 0
	for k, v := range boroughZoneCountMap {
		items = append(items, kv{k, v})
		total += v
	}

	sort.Slice(items, func(i, j int) bool {
		if byCount {
			return items[i].Value > items[j].Value
		}
		return items[i].Key < items[j].Key
	})

	t := table.New().
		Border(lipgloss.RoundedBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Color("240"))).
		StyleFunc(func(row, col int) lipgloss.Style {
			if row == table.HeaderRow {
				return headerStyle
			}
			return cellStyle
		}).
		Headers("BOROUGH", "ZONE COUNT")

	for _, item := range items {
		t.Row(item.Key, strconv.Itoa(item.Value))
	}

	fmt.Println(titleStyle.Render("Summary: " + filePath))
	fmt.Println(t.Render())
	fmt.Printf("Total rows counted: %d\n", total)
}
