package main

import ("fmt"
 		"strings"
		"bufio"
		"os"
)
func getInput() (toEncrypt bool, encoding string, message string) {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("Select operation (1/2)\n")
		fmt.Println("1. Encrypt.")
		fmt.Println("2. Decrypt.\n")
		input := ""
		fmt.Scanln(&input)
		
		if input == "1" {
			toEncrypt = true
			break
		} else if input == "2" {
			toEncrypt = false
			break
		} else if len(input) == 0 {
			fmt.Println("!!!\nNo input! Try again.\n!!!\n")
		} else {
				fmt.Println("\n!!!\nInvalid input!!\n!!!\n")				
			}
	}
	
	for {
			fmt.Println("Select cypher (1-3):\n")
			fmt.Println("1. ROT13.")
			fmt.Println("2. Reverse.")
			fmt.Println("3. Ceasar\n")
			encryption := ""
			fmt.Scanln(&encryption)
			if encryption == "1" {
				encoding = "rot13"
				break
			} else if encryption == "2" {
				encoding = "reverse"
				break
			} else if encryption == "3" {
				encoding = "ceasar"
				break
			} else if encryption == "" {
			fmt.Println("!!!\nNo input! Try again.\n!!!\n")
			} else {
				fmt.Println("Invalid input\n")
			}
	}

	for {
			fmt.Println("\nEnter the message:")
			input,_:= reader.ReadString('\n')
			message = strings.TrimSpace(input)
			if message != "" {
				break
			} else if input == "" {
			fmt.Println("No input! Try again.")
			}
	}
	return
}
	
