// Package report formats completed simulation results
package report

import (
	"cashbackmerge/internal/campaign"
	"cashbackmerge/internal/simulation"
	"fmt"
	"maps"
	"math/big"
	"slices"
	"strings"
)

// Markdown renders a result returned by simulation.Run
func Markdown(result simulation.Result) string {
	var out strings.Builder
	fmt.Fprintln(&out, "# Отчёт Cashback Merge")
	fmt.Fprintf(&out, "\n- Игроков: %d\n- Поле: %d×%d\n- Лимит ходов: %d\n- Seed: %d\n- Стратегия: %s\n", result.Players, result.BoardSize, result.BoardSize, result.MovesLimit, result.Seed, result.Strategy)
	fmt.Fprintf(&out, "- Порог максимальной награды: %d%%\n", result.MaxRewardCashback)
	fmt.Fprintf(&out, "- Средний score: %d/%d (%s)\n- Максимальный score: %d\n", result.TotalScore, result.Players, fraction(result.TotalScore, result.Players).FloatString(2), result.MaxScore)
	fmt.Fprintf(&out, "- Игроков с максимальной наградой: %d\n", result.MaxRewardPlayers)
	fmt.Fprintf(&out, "- Фактическая доля: %d/%d (%s%%)\n", result.MaxRewardPlayers, result.Players, percent(result.MaxRewardPlayers, result.Players))
	fmt.Fprintf(&out, "- Допустимая доля: %d/%d (%s%%)\n", result.MaxRewardAllowedRate, campaign.ProbabilityScale, percent(result.MaxRewardAllowedRate, campaign.ProbabilityScale))
	fmt.Fprintf(&out, "- Статус: **%s**\n", status(result))
	fmt.Fprintln(&out, "\n## Максимальные плитки\n\n| Плитка | Игроков | Доля |\n| --- | ---: | ---: |")
	for _, value := range slices.Sorted(maps.Keys(result.MaxTiles)) {
		count := result.MaxTiles[value]
		fmt.Fprintf(&out, "| %d%% | %d | %s%% |\n", value, count, percent(count, result.Players))
	}
	fmt.Fprintln(&out, "\n## Награды\n\n| Награда | Игроков | Доля |\n| ---: | ---: | ---: |")
	for _, value := range slices.Sorted(maps.Keys(result.Rewards)) {
		count := result.Rewards[value]
		fmt.Fprintf(&out, "| %d | %d | %s%% |\n", value, count, percent(count, result.Players))
	}
	return out.String()
}

func fraction(numerator, denominator uint64) *big.Rat {
	return new(big.Rat).SetFrac(new(big.Int).SetUint64(numerator), new(big.Int).SetUint64(denominator))
}

func percent(numerator, denominator uint64) string {
	value := fraction(numerator, denominator)
	value.Mul(value, big.NewRat(100, 1))
	return value.FloatString(6)
}

func status(result simulation.Result) string {
	if result.WithinLimit() {
		return "OK"
	}
	return "FAILED"
}
