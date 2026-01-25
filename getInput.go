package main

func getInput() (toEncrypt bool, encoding string, message string) {

	var input int	//Select operation input
	var encryption int //encryption selection input

	for {
		fmt.Println("\nWelcome to the Cypher Tool!\n")
		fmt.Println("Select operation (1/2)\n")
		fmt.Println("1. Encrypt.")
		fmt.Println("2. Decrypt.\n")
		fmt.Scan(&input)
		
		if input == 1 {
			toEncrcypt = true
			break
		} else if input == 2 {
			toEncrypt = false
			break
		}
	}
	
	for {
			fmt.Println("Select cypher (1-3):\n")
			fmt.Println("1. ROT13.")
			fmt.Println("2. Reverse.")
			fmt.Println("3. Ceasar\n")
			fmt.Scan(&encryption)
			if encryption == 1 {
				encoding = "rot13"
				break
			} else if encryption == 2 {
				encoding = "reverse"
				break
			} else if encryption == 3 {
				encoding = "ceasar"
				break
			}
	}

	for {
			fmt.Println("\nEnter the message:")
			fmt.Scan(&message)
			message = strings.TrimSpace(message)
			if message != "" {
				break
			}
	}
	return toEncrypt, encoding, message
}
	
