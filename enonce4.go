package main

import "fmt"

func main() {
	var vitesse int16
	var limite int16
	fmt.Print("quelle est la vitesse mesurer")
	fmt.Scan(vitesse)
	fmt.Print("quelle est la limite de vitesse")
	fmt.Scan(limite)
	if vitesse > limite {
		fmt.Println("le conducteur est en excès de vitesse.")
	} else {
		fmt.Println("le conducteur est en règle")
	}
}
