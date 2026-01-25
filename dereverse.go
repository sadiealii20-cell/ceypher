package main

func decrypt_reverse(s string) string {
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
