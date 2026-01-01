package main

import (
	"fmt"
	"math/rand"
	"time"
)

type Fighter struct {
	name string

	maxHP int

	currentHP int

	baseDamage int

	critChance int
}

type BattleStats struct {
	totalRounds int

	playerWins int

	enemyWins int

	draws int

	critHits int
}

func newFighters() (Fighter, Fighter) {

	defender := Fighter{

		name: "Defender",

		maxHP: 110,

		currentHP: 110,

		baseDamage: 15,

		critChance: 25,
	}

	attacker := Fighter{

		name: "Attacker",

		maxHP: 90,

		currentHP: 90,

		baseDamage: 18,

		critChance: 30,
	}

	return defender, attacker

}

func isAlive(f Fighter) bool {

	return f.currentHP > 0

}

func attack(attacker *Fighter, defender *Fighter) (int, bool) {

	roll := rand.Intn(100)

	damage := attacker.baseDamage

	crit := false

	if roll <= attacker.critChance {

		damage = damage * 2

		crit = true

	}

	defender.currentHP = defender.currentHP - damage

	if defender.currentHP < 0 {

		defender.currentHP = 0

	}

	return damage, crit

}

func simulateBattle(rounds int) BattleStats {

	stats := BattleStats{}

	for r := 1; r <= rounds; r++ {

		fmt.Println("\n=== Round", r, "===")

		stats.totalRounds++

		defender, attacker := newFighters()

		maxTurns := 10

		for turn := 0; turn <= maxTurns; turn++ {

			fmt.Println("Turn", turn+1)

			dmg, crit := attack(&defender, &attacker)

			fmt.Println(defender.name, "hits", attacker.name, "for", dmg, "damage")

			if crit {

				stats.critHits++

			}

			if !isAlive(defender) || !isAlive(attacker) {

				break

			}

			dmg2, crit2 := attack(&attacker, &defender)

			fmt.Println(attacker.name, "hits", defender.name, "for", dmg2, "damage")

			if crit2 {

				stats.critHits++

			}

			if !isAlive(defender) || !isAlive(attacker) {

				break

			}

		}

		fmt.Println("End of round", r, "-", defender.name, "HP:", defender.currentHP, "Attacker HP:", attacker.currentHP)

		if defender.currentHP <= 0 && attacker.currentHP <= 0 {

			stats.draws++

		} else if defender.currentHP <= 0 {

			stats.enemyWins++

		} else if attacker.currentHP <= 0 {

			stats.playerWins++

		} else {

			stats.draws++

		}

	}

	return stats

}

func printSummary(stats BattleStats) {

	fmt.Println("\n=== Battle summary ===")

	fmt.Println("Total rounds:", stats.totalRounds)

	fmt.Println("Defender wins:", stats.playerWins)

	fmt.Println("Attacker wins:", stats.enemyWins)

	fmt.Println("Draws:", stats.draws)

	fmt.Println("Critical hits:", stats.critHits)

	if stats.playerWins > stats.enemyWins {

		fmt.Println("Result: defender successfully holds the server room.")

	} else if stats.enemyWins > stats.playerWins {

		fmt.Println("Result: attacking squad dominates the battlefield.")

	} else {

		fmt.Println("Result: balanced fight, need more training data.")

	}

}

func main() {
	rand.Seed(time.Now().UnixNano())
	fmt.Println("Battle simulation started at", time.Now())

	rounds := 3
	stats := simulateBattle(rounds)

	printSummary(stats)
}
