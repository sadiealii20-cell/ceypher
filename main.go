package main

func main() {
	toEncrcypt, encoding, message := getInput()

	if toEncrypt == true {
		if encoding == "rot13" {
			return encrypt_rot13(message)
		} else if encoding == "reverse" {
			return encrypt_reverse(message)
		} else if encoding == "ceasar" {
			return encrypt_ceasar(message)
		}
	} 
	if toEncrypt == false {
		if encoding == "rot13" {
			return decrypt_rot13(message)
		} else if encoding == "reverse" {
			return decrypt_revers(massege)
		} else if encoding == "ceasar" {
			return decrypt_ceasar(message)
		}
	}
}