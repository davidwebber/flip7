package main

import (
	"fmt"
	"math/rand"
)

var debug = false
var maxCards = 15

func contains(slice []int, item int) bool {
	for _, v := range slice {
		if v == item {
			return true
		}
	}
	return false
}

func BuildDeck() []int {
	// build the deck
	deck := []int{0}
	for i := 1; i <= 12; i++ {
		for j := 1; j <= i; j++ {
			deck = append(deck, i)
		}
	}
	if debug {
		fmt.Println("new deck:", deck)
	}

	// shuffle the deck
	rand.Shuffle(len(deck), func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })

	if debug {
		fmt.Println("shuffled deck:", deck)
	}
	return deck
}

func DrawUntilBustOr7(deck []int) int {
	// draw until bust (new card already in hand) or maxCard cards drawn
	hand := []int{}
	for {
		card := deck[0]
		deck = deck[1:]
		hand = append(hand, card)
		if debug {
			fmt.Println("drew:", card, "hand:", hand)
		}
		if len(hand) >= 2 && contains(hand[:len(hand)-1], card) {
			if debug {
				fmt.Println("bust! drew a duplicate card")
			}
			break
		}
		if len(hand) == maxCards {
			if debug {
				fmt.Println("win! drew maxCards cards without busting")
			}
			break
		}
	}

	return len(hand)
}

func main() {
	fmt.Println("Starting...")

	// instantiate an array of length 7 filled with 0s
	scores := make([]int, maxCards)

	// play 1000 games and record the score (number of cards drawn)
	for i := 0; i < 1000000; i++ {
		deck := BuildDeck()
		nCards := DrawUntilBustOr7(deck)
		scores[nCards-1]++
	}

	// print the scores
	fmt.Println("Scores (number of games that ended with n cards drawn):")
	for i, score := range scores {
		fmt.Printf("%d cards: %d games\n", i+1, score)
	}

}
