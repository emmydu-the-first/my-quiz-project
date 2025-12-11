package main

import (
	"fmt"
)

const (
	ColorRed   = "\033[31m"
	ColorGreen = "\033[32m"
	ColorReset = "\033[0m"
)

func main() {

	fmt.Println("Welcome to Emmydu's General Quiz Game!")
	fmt.Printf("What is your name?: ")

	var name string
	fmt.Scan(&name)
	fmt.Printf(ColorGreen+"hey %v, welcome to my game.\n", name+ColorReset)

	fmt.Printf("How old are you?: ")
	var age int
	fmt.Scan(&age)

	if age >= 25 {
		fmt.Println(ColorGreen + "You are eligible to play." + ColorReset)
	} else {
		fmt.Println(ColorRed + "You are not eligible to play 😜😜." + ColorReset)
		return
	}

	score := 0
	questions := 18

	fmt.Printf("What is the name of the smallest country in the world?: ")

	var answer string
	fmt.Scan(&answer)

	if answer == "Vatican" || answer == "vatican" {
		fmt.Println(ColorGreen + "nice one 🤓🤓" + ColorReset)
		score++
	} else {
		fmt.Println(ColorRed + "No naw 😭😭" + ColorReset)
	}

	fmt.Printf("What's the name of a word or sentence that can read the same even when spelt backward?: ")

	fmt.Scan(&answer)
	if answer == "Palindrome" || answer == "palindrome" {
		fmt.Println(ColorGreen + "Nice one 🤓🤓" + ColorReset)
		score++
	} else {
		fmt.Println(ColorRed + "No naw 😭😭" + ColorReset)
	}

	fmt.Printf("Which city is known as THE ETERNAL CITY?: ")

	fmt.Scan(&answer)
	if answer == "Rome" || answer == "rome" {
		fmt.Println(ColorGreen + "Nice one 🤓🤓" + ColorReset)
		score++
	} else {
		fmt.Println(ColorRed + "No naw 😭😭" + ColorReset)
	}

	fmt.Printf("In which country would you find Mount Kilimanjaro?: ")

	fmt.Scan(&answer)
	if answer == "Tanzania" || answer == "tanzania" {
		fmt.Println(ColorGreen + "Nice one 🤓🤓" + ColorReset)
		score++
	} else {
		fmt.Println(ColorRed + "No naw 😭😭" + ColorReset)
	}

	fmt.Printf("what is the name of the only mammal that is capable of flight?: ")

	fmt.Scan(&answer)
	if answer == "Bat" || answer == "bat" {
		fmt.Println(ColorGreen + "Nice one 🤓🤓" + ColorReset)
		score++
	} else {
		fmt.Println(ColorRed + "No naw 😭😭" + ColorReset)
	}

	fmt.Printf("what is the name of the planet known as the RED PLANET?: ")

	fmt.Scan(&answer)
	if answer == "Mars" || answer == "mars" {
		fmt.Println(ColorGreen + "Nice one 🤓🤓" + ColorReset)
		score++
	} else {
		fmt.Println(ColorRed + "No naw 😭😭" + ColorReset)
	}

	fmt.Printf("Which is the smallest continent in the world?: ")

	fmt.Scan(&answer)
	if answer == "Australia" || answer == "australia" {
		fmt.Println(ColorGreen + "Nice one 🤓🤓" + ColorReset)
		score++
	} else {
		fmt.Println(ColorRed + "No naw 😭😭" + ColorReset)
	}

	fmt.Printf("Which is the largest country in Africa?: ")

	fmt.Scan(&answer)
	if answer == "Algeria" || answer == "algeria" {
		fmt.Println(ColorGreen + "Nice one 🤓🤓" + ColorReset)
		score++
	} else {
		fmt.Println(ColorRed + "No naw 😭😭" + ColorReset)
	}

	fmt.Printf("Which is the largest country in the world?: ")

	fmt.Scan(&answer)
	if answer == "Russia" || answer == "russia" {
		fmt.Println(ColorGreen + "Nice one 🤓🤓" + ColorReset)
		score++
	} else {
		fmt.Println(ColorRed + "No naw 😭😭" + ColorReset)
	}

	fmt.Printf("What is the hardest natural substance on earth?: ")

	fmt.Scan(&answer)
	if answer == "Diamond" || answer == "diamond" {
		fmt.Println(ColorGreen + "Nice one 🤓🤓" + ColorReset)
		score++
	} else {
		fmt.Println(ColorRed + "No naw 😭😭" + ColorReset)
	}

	fmt.Printf("What is the most common liquid metal?: ")

	fmt.Scan(&answer)
	if answer == "Mecury" || answer == "mecury" {
		fmt.Println(ColorGreen + "Nice one 🤓🤓" + ColorReset)
		score++
	} else {
		fmt.Println(ColorRed + "No naw 😭😭" + ColorReset)
	}

	fmt.Printf("what is the name of the fastest land animal?: ")

	fmt.Scan(&answer)
	if answer == "Cheetah" || answer == "cheetah" {
		fmt.Println(ColorGreen + "Nice one 🤓🤓" + ColorReset)
		score++
	} else {
		fmt.Println(ColorRed + "No naw 😭😭" + ColorReset)
	}

	fmt.Printf("Which is the largest organ of the human body?: ")

	fmt.Scan(&answer)
	if answer == "Skin" || answer == "skin" {
		fmt.Println(ColorGreen + "Nice one 🤓🤓" + ColorReset)
		score++
	} else {
		fmt.Println(ColorRed + "No naw 😭😭" + ColorReset)
	}

	fmt.Printf("Which country has the largest population in the world?: ")

	fmt.Scan(&answer)
	if answer == "India" || answer == "india" {
		fmt.Println(ColorGreen + "Nice one 🤓🤓" + ColorReset)
		score++
	} else {
		fmt.Println(ColorRed + "No naw 😭😭" + ColorReset)
	}

	fmt.Printf("What is the most abundant gas in the Earth's atmosphere?: ")

	fmt.Scan(&answer)
	if answer == "Nitrogen" || answer == "nitrogen" {
		fmt.Println(ColorGreen + "Nice one 🤓🤓" + ColorReset)
		score++
	} else {
		fmt.Println(ColorRed + "No naw 😭😭" + ColorReset)
	}

	fmt.Printf("What is the name for the art of designing letters or words with hands?: ")

	fmt.Scan(&answer)
	if answer == "Calligraphy" || answer == "calligraphy" {
		fmt.Println(ColorGreen + "Nice one 🤓🤓" + ColorReset)
		score++
	} else {
		fmt.Println(ColorRed + "No naw 😭😭" + ColorReset)
	}

	fmt.Printf("What is the name of the biggest bird on earth?: ")

	fmt.Scan(&answer)
	if answer == "Ostrich" || answer == "ostrich" {
		fmt.Println(ColorGreen + "Nice one 🤓🤓" + ColorReset)
		score++
	} else {
		fmt.Println(ColorRed + "No naw 😭😭" + ColorReset)
	}

	fmt.Printf("is water an element or a compound?: ")

	fmt.Scan(&answer)
	if answer == "Compound" || answer == "compound" {
		fmt.Println(ColorGreen + "Nice one 🤓🤓" + ColorReset)
		score++
	} else {
		fmt.Println(ColorRed + "No naw 😭😭" + ColorReset)
	}

	fmt.Printf("You scored %v out of %v.\n", score, questions)
	percent := (float64(score) / float64(questions)) * 100
	fmt.Printf("You got: %v%%.\n", percent)

}
