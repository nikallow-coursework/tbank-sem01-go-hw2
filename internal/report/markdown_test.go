package report

import (
	"cashbackmerge/internal/campaign"
	"cashbackmerge/internal/game"
	"cashbackmerge/internal/simulation"
	"strings"
	"testing"
)

func TestMarkdownContainsRequiredStatisticsInNumericOrder(t *testing.T) {
	t.Parallel()

	result := simulation.Result{
		Players: 5, BoardSize: 4, MovesLimit: 100, Seed: 42, Strategy: "random",
		MaxRewardCashback: 32, MaxRewardAllowedRate: 200000, MaxRewardPlayers: 1,
		MaxTiles: map[game.Cashback]uint64{32: 1, 2: 3, 16: 1},
		Rewards:  map[uint64]uint64{2000: 1, 0: 3, 500: 1}, TotalScore: 101, MaxScore: 50,
	}

	text := Markdown(result)

	for _, want := range []string{
		"Игроков: 5", "Лимит ходов: 100", "Seed: 42", "Стратегия: random",
		"Средний score: 101/5 (20.20)", "Максимальный score: 50",
		"Игроков с максимальной наградой: 1", "Фактическая доля: 1/5 (20.000000%)",
		"Допустимая доля: 200000/1000000 (20.000000%)", "Статус: **OK**",
		"| 2% | 3 | 60.000000% |\n| 16% | 1 | 20.000000% |\n| 32% | 1 | 20.000000% |",
		"| 0 | 3 | 60.000000% |\n| 500 | 1 | 20.000000% |\n| 2000 | 1 | 20.000000% |",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q", want)
		}
	}

	for _, unwanted := range []string{
		"точно:",
		"Средний score и проценты округлены только для вывода. Статус проверен по точным значениям.",
	} {
		if strings.Contains(text, unwanted) {
			t.Errorf("unexpected %q", unwanted)
		}
	}

	result.MaxRewardAllowedRate = 199999
	if !strings.Contains(Markdown(result), "Статус: **FAILED**") {
		t.Fatal("limit violation not reported")
	}
}

func TestMarkdownReproducibleAfterSimulation(t *testing.T) {
	t.Parallel()

	config, err := campaign.LoadFile("../../examples/campaign.json")
	if err != nil {
		t.Fatal(err)
	}

	options := simulation.Options{Players: 10, Seed: 42, Strategy: "random"}

	first, err := simulation.Run(config, options)
	if err != nil {
		t.Fatal(err)
	}

	second, err := simulation.Run(config, options)
	if err != nil {
		t.Fatal(err)
	}

	if Markdown(first) != Markdown(second) {
		t.Fatal("report is not reproducible")
	}
}

func TestPercentUsesExactArithmetic(t *testing.T) {
	t.Parallel()

	if got := percent(1, 3); got != "33.333333" {
		t.Fatalf("percent=%q", got)
	}
}
