package main

import "fmt"

func main() {
	toEncrypt, encoding, message := getInput()

	switch toEncrypt {
	case true:
		if encoding == "rot13" {
			fmt.Println("\nEncrypted message using ROT13:")
			fmt.Println(encrypt_rot13(message))
		} else if encoding == "reverse" {
			fmt.Println("\nEncrypted message using reverse:")
			fmt.Println(encrypt_reverse(message))
		} else if encoding == "ceasar" {
			fmt.Println("\nEncrypted message using ceasar:")
			fmt.Println(encrypt_ceasar(message))
		}
	case false:
		
	if encoding == "rot13" {
		fmt.Println("\nDecrypted message using ROT13:")
		fmt.Println(decrypt_rot13(message))
		} else if encoding == "reverse" {
			fmt.Println("\nDecrypted message using reverse:")
			fmt.Println(decrypt_reverse(message))
	} else if encoding == "ceasar" {
		fmt.Println("\nDecrypted message using ceasar:")
		fmt.Println(decrypt_ceasar(message))
	}
}
	return
}

/* 	if toEncrypt == true {
		if encoding == "rot13" {
			return encrypt_rot13(message)
		} else if encoding == "reverse" {
			return encrypt_reverse(message)
		} else if encoding == "ceasar" {
			return encrypt_ceasar(message)
		}
	}  */
/* 	if toEncrypt == false {
		if encoding == "rot13" {
				return decrypt_rot13(message)
			} else if encoding == "reverse" {
				return decrypt_reverse(message)
		} else if encoding == "ceasar" {
			return decrypt_ceasar(message)
		}
} */
