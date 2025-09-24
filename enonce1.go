package main

import "fmt"

func main() {
	var age int8
	fmt.Print("Entrez l'âge : ")
	fmt.Scan(&age)

	if age >= 18 {
		fmt.Println("Personne majeure.")
	} else {
		fmt.Println("Personne mineure.")
	}
}
