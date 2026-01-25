package main

func main() {
	toEncrypt, encoding, message := getInput()

	switch toEncrypt {
	case true:
		if encoding == "rot13" {
			return encrypt_rot13(message)
		} else if encoding == "reverse" {
			return encrypt_reverse(message)
		} else if encoding == "ceasar" {
			return encrypt_ceasar(message)
		}
	case false:
		
	if encoding == "rot13" {
			return decrypt_rot13(message)
		} else if encoding == "reverse" {
			return decrypt_reverse(message)
	} else if encoding == "ceasar" {
		return decrypt_ceasar(message)
	}
}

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
