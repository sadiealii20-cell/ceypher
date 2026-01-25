package main

func encrypt_ceasar(s string) string {

	encrypted := ""

	for i := len(s) - 1; i >= 0; i -= 1 {						
		character := rune(s[i])
		if character >= 'a' && character <= 'z' {				
			character = 'a' + (character - 'a' + 2) % 26		
		} else if character >= 'A' && character <= 'Z' {		
			character = 'A' + (character - 'A' + 2) % 26 
		}
		encrypted = string(character) + encrypted				
		
	}
	return encrypted
}
