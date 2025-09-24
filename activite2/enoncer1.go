package main

import "fmt"

// bubbleSort trie une slice d'entiers en utilisant l'algorithme du tri à bulles
func bubbleSort(A []int) {
	n := len(A)
	var echanger bool

	for {
		echanger = false
		for i := 1; i < n; i++ {
			if A[i-1] > A[i] {
				// Échange les éléments A[i-1] et A[i]
				A[i-1], A[i] = A[i], A[i-1]
				echanger = true
			}
		}
		if !echanger {
			break // Sortie de la boucle si aucun échange
		}
	}
}

func main() {
	liste := []int{5, 2, 9, 1, 5, 6}
	fmt.Println("Avant le tri :", liste)
	bubbleSort(liste)
	fmt.Println("Après le tri :", liste)
}
