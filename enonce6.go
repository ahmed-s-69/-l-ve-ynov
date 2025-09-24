package main

import "fmt"

func main() {
	var note uint8
	fmt.Print("Entrez la note sur 20 : ")
	fmt.Scan(&note)

	if note < 0 || note > 20 {
		fmt.Println("Erreur : note invalide.")
		return
	}

	switch {
	case note < 10:
		fmt.Println("Échec.")
	case note < 12:
		fmt.Println("Passable.")
	case note < 16:
		fmt.Println("Bien.")
	default:
		fmt.Println("Excellent.")
	}
}
