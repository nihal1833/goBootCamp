package main

import (
	"fmt"
)

type RapidoRating struct {
	aspect  string
	rating  int
	comment string
	user    string
}

func main() {
	ratings := []RapidoRating{
		{"Captain Behaviour", 5, "Very polite and helpful.", "Ramesh"},
		{"Timeliness", 4, "Reached on time.", "Suresh"},
		{"Ride Safety", 3, "Okay, could be smoother.", "Dinesh"},
		{"Helmet Availability", 2, "Helmet not provided.", "Pawan"},
		{"Route Knowledge", 1, "Took a long route.", "Ravi"},
	}

	for i, r := range ratings {
		fmt.Printf("\n%d. Aspect: %s\n   User: %s\n   Rating: %d★\n   Comment: %s\n",
			i+1, r.aspect, r.user, r.rating, r.comment)

		if r.rating < 1 || r.rating > 5 {
			fmt.Println("   -> Invalid rating detected!")
			continue
		}

		switch r.rating {
		case 5:
			fmt.Println("   -> 🌟 Excellent")
		case 4:
			fmt.Println("   -> 👍 Great")
		case 3:
			fmt.Println("   -> 🙂 Good")
		case 2:
			fmt.Println("   -> 😐 Average")
		case 1:
			fmt.Println("   -> 🙁 Poor")
		default:
			fmt.Println("   -> Invalid rating.")
		}
	}
}
