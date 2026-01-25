package main


func encrypt_rot13(s string) string {
	
	encrypted := ""

	for i := len(s) - 1; i >= 0; i -= 1 {						// Iterate through the string in reverse to build the result 
		character := rune(s[i])
		if character >= 'a' && character <= 'z' {				// For lowercase letters 
			character = 'a' + (character - 'a' + 13) % 26		// Normalize to 0-25, add 13 and use modulo to make sure to wrap around
		} else if character >= 'A' && character <= 'Z' {		// For uppercase letters
			character = 'A' + (character - 'A' + 13) % 26 
		} else {
			encrypted = string(character) + encrypted
		}
		encrypted = string(character) + encrypted				// Add the processed character to the front of the string
		
	}
	return encrypted
}
