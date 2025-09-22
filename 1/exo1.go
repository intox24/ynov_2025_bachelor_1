package main

import "fmt"

var majeure bool
var age int8
var prenom string

func main() {
	if age >= 18 {
		majeure = true
	} else {
		majeure = false
	}
	fmt.Println(prenom, "veuillez envoyer le document pour confirmer votre âge")
}
