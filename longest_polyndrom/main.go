package main

import "fmt"

func longestPalindrome(s string) string {
	//polyndromes := make(map[string]bool)
	//maxLen := map[int]string{}
	//maxi := 0
	//for i := 0; i < len(s); i++ {
	//	for j := i; j < len(s); j++ {
	//		_, ok := polyndromes[s[i:j+1]]
	//		if !ok {
	//			polyndromes[s[i:j+1]] = true
	//		}
	//
	//	}
	//}
	//for subString, _ := range polyndromes {
	//	if len(subString) < maxi {
	//		continue
	//	}
	//	for i := 0; i < len(subString)/2+1; i++ {
	//		if subString[i] != subString[len(subString)-1-i] {
	//			polyndromes[subString] = false
	//			break
	//		}
	//	}
	//	if polyndromes[subString] && len(subString) > maxi {
	//		maxi = len(subString)
	//		maxLen[maxi] = subString
	//	}
	//}
	//
	//return maxLen[maxi]
	if len(s) == 0 {
		return ""
	}

	maxStart := 0
	maxLen := 1

	for i := 0; i < len(s); i++ {
		for j := i; j < len(s); j++ {
			if j-i+1 <= maxLen {
				continue
			}

			isPalindrome := true
			for l, r := i, j; l < r; l, r = l+1, r-1 {
				if s[l] != s[r] {
					isPalindrome = false
					break
				}
			}

			if isPalindrome {
				maxStart = i
				maxLen = j - i + 1
			}
		}
	}

	return s[maxStart : maxStart+maxLen]

}

func main() {
	fmt.Println(longestPalindrome("babad"))
	fmt.Println(longestPalindrome("vthbaypbzzfrgeqkfsazhvocumiiblrrcxprqhpdkifncwazfrhmimewubfxmgehebepiuhkvghnbtvyckioxavjcezgbpztkimjmugprtwhsbthytmznfdihgtiuogiixshdqhczbkhswgfqfeaxajozaazczvfbnhzgazmcvplwutfdoatytwxpoxyzggjysobgdkurqdocpakcaxzvfcpagipbqfdfwhzitlezfpdhayrroztwgfqmcfkrphzehxbyioqxxvusvhqktmdovrwlijwjdxccylqqhbfbsmmjpgknxpivysnvedjmnasjtaufzdopjmzfubyxcrfqwaulbqnhezmtaygstdtldkqeeeeqkdltdtsgyatmzehnqbluawqfrcxybufzmjpodzfuatjsanmjdevnsyvipxnkgpjmmsbfbhqqlyccxdjwjilwrvodmtkqhvsuvxxqoiybxhezhprkfcmqfgwtzorryahdpfzeltizhwfdfqbpigapcfvzxackapcodqrukdgbosyjggzyxopxwtytaodftuwlpvcmzagzhnbfvzczaazojaxaefqfgwshkbzchqdhsxiigouitghidfnzmtyhtbshwtrpgumjmiktzpbgzecjvaxoikcyvtbnhgvkhuipebehegmxfbuwemimhrfzawcnfikdphqrpxcrrlbiimucovhzasfkqegrfzzbpyabhtv"))

}
