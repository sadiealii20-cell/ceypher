package main

import (
	"fmt"
	"strings"
)

func main() { 											//main program
	start := true	//Running program(on/off)
	var input int	//Select operation input
	var encryption int //encryption selection input
	var decryption int //decrypytion selection input
	i := ""

	for start == true {									//Beginning of the program
		fmt.Println("Welcome to the Cypher Tool!\n")
		fmt.Println("Select operation (1/2)\n")
		fmt.Println("1. Encrypt.")
		fmt.Println("2. Decrypt.\n")
		fmt.Scan(&input)

		switch input {
			case 1:											//encrypt
				fmt.Println("Select cypher (1/2):\n")
				fmt.Println("1. ROT13.")
				fmt.Println("2. Reverse.\n")
				fmt.Scan(&encryption)
				fmt.Println("\nEnter the message:")
				switch encryption {
					case 1:
						fmt.Scan(&i)
						i = strings.TrimSpace(i)
					case 2:
						fmt.Scan(&i)
						i = strings.TrimSpace(i)
						j := reverse(i)
						fmt.Printf("Encrypted message using reverse:\n%s\n", j)
					case 3:
						fmt.Scan(&i)
			}	
			
			case 2:										 //decrypt
				fmt.Println("Select cypher (1/2):\n")
				fmt.Println("1. ROT13.")
				fmt.Println("2. Reverse.\n")
				fmt.Scan(&decryption)
				fmt.Println("\nEnter the message:")
				switch decryption {
					case 1:
						fmt.Scan(&i)
					case 2:
						fmt.Scan(&i)
					case 3:
						fmt.Scan(&i)
					}
		default:
			fmt.Println("Wrong input!")
		}

	}

}
/*
func getInput() (toEncrypt bool, encoding string, message string) {
	switch {
		case toEncrypt == true && encoding == ROT13:

		case toEncrypt == false && encoding == ROT13:
		
		case toEncrypt == true && encoding == Reverse:

		case toEncrypt == false && encoding == Reverse:

	}
}
*/
func reverse(s string) string {
	var result string
	
	for i := 0; i < len(s); i++ {
		if s[i] >= 'a' && s[i] <= 'z' {
			reverse := 'z' - (rune(s[i]) - 'a')
			result += string(reverse)
		} else if s[i] >= 'A' && s[i] <= 'Z' {
			reverse := 'Z' - (rune(s[i]) - 'A')
			result += string(reverse)
		} else {
			result += string(s[i])
		}
		

	}		
		return result
}

