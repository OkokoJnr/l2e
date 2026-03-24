package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"strconv"
)

func QuadB(x, y int) string {
	result :=""
if(x>0 && y>0){
		for i:= 0; i < y; i++ {
		for j:= 0; j < x; j++ {
			if(i==0){
				if(j==0){
					//z01.PrintRune('/')
					result += "/"
				}else if(j==x-1){
					//z01.PrintRune('\\')
					result += "\\"
				}else{
					//z01.PrintRune('*')
					result += "*"
				}
			}else if(i==y-1){
				if(j==0){
					//z01.PrintRune('\\')
					result += "\\"
				}else if(j==x-1){
					//z01.PrintRune('/')
					result += "/"
				}else{
					//z01.PrintRune('*')
					result += "*"
				}
			}else{
				if(j==0 || j==x-1){
					//z01.PrintRune('*')
					result += "*"
				}else{
					//z01.PrintRune(' ')
					result += " "
				}
			}
			
		}
		//z01.PrintRune('\n')
		result += "\n"
	}
}else{
	//z01.PrintRune(' ')
	result += " "
}
return result
}



func QuadA(x, y int) string {
	result :=""
	if x > 0 && y > 0 {
		for i := 0; i < y; i++ {
			for j := 0; j < x; j++ {
				if i == 0 || i == y-1 {
					if j == 0 || j == x-1 {
						//z01.PrintRune('o')
						result += "o"
				
					} else {
						//z01.PrintRune('-')
						result += "-"

					}
				} else {
					if j == 0 || j == x-1 {
						//z01.PrintRune('|')
						result += "|"
					

					} else {
						//z01.PrintRune(' ')
						result += " "
					}
				}

			}
			//z01.PrintRune('\n')
			result += "\n"
		}
	} else {
		//z01.PrintRune(' ')
	}
	return  result 
}



func QuadC(x, y int) string {
	result :=""
if(x>0 && y>0){
		for i:= 0; i < y; i++ {
		for j:= 0; j < x; j++ {
			if(i==0){
				if(j==0 || j==x-1){
					//z01.PrintRune('A')
					result += "A"
				}else{
					//z01.PrintRune('B')
					result += "B"
				}
			}else if(i==y-1){
				if(j==0 || j==x-1){
					//z01.PrintRune('C')
					result += "C"
				}else{
					//z01.PrintRune('B')
					result += "B"
				}
			}else{
				if(j==0 || j==x-1){
					//z01.PrintRune('B')
					result += "B"
				}else{
					//z01.PrintRune(' ')
					result += " "
				}
			}
			
		}
		//z01.PrintRune('\n')
		result += "\n"
	}
}else{
	//z01.PrintRune(' ')
	result += " "
}
return result
}



func QuadD(x, y int) string {
	result :=""
if(x>0 && y>0){
		for i:= 0; i < y; i++ {
		for j:= 0; j < x; j++ {
			if(i==0 || i==y-1){
				if(j==0){
					//z01.PrintRune('A')
					result += "A"
				}else if(j==x-1){
					//z01.PrintRune('C')
					result += "C"
					}else{
					//z01.PrintRune('B')
					result += "B"
				}
			}else{
				if(j==0 || j==x-1){
					//z01.PrintRune('B')
					result += "B"	
				}else{
					//z01.PrintRune(' ')
					result += " "
				}
			}
			
		}
		//z01.PrintRune('\n')
		result += "\n"
	}
}else{
	//z01.PrintRune(' ')
	result += " "	
}
return result
}



func QuadE(x, y int) string {
	result :=""	
	if x > 0 && y > 0 {
		for i := 0; i < y; i++ {
			for j := 0; j < x; j++ {
				if i == 0 {
					if j == 0 {
						//z01.PrintRune('A')
						result += "A"
					} else if j == x-1 {
						//z01.PrintRune('C')
						result += "C"

					} else {
						//z01.PrintRune('B')
						result += "B"
					}
				} else if i == y-1 {
					if j == 0 {
						//z01.PrintRune('C')
						result += "C"
					} else if j == x-1 {
						//z01.PrintRune('A')
						result += "A"
					} else {
						//z01.PrintRune('B')
						result += "B"
					}
				} else {
					if j == 0 || j == x-1 {
						//z01.PrintRune('B')
						result += "B"
					} else {
						//z01.PrintRune(' ')
						result += " "
					}
				}

			}
			//z01.PrintRune('\n')
			result += "\n"
		}
	} else {
		//z01.PrintRune(' ')
		result += " "
	}
	return result
}

func TrimNewlines(s string) string {
    i := len(s) - 1
    for i >= 0 && (s[i] == '\n' || s[i] == '\r') {
        i--
    }
    return s[:i+1]
}

func main() {
	inputBytes, err := io.ReadAll(os.Stdin)
	if err != nil {
		return
	}
	input := string(inputBytes)

	fmt.Println("Received shape:")
	inputReplace := strings.ReplaceAll(input, "\r\n", "\n")

	i := len(inputReplace) - 1
	for i >= 0 && (inputReplace[i] == '\n' || inputReplace[i] == '\r') {
		i--
	}
	inputTrimmed := inputReplace[:i+1]
	height := 1
	for i:=0; i<len(inputTrimmed); i++ {
		if inputTrimmed[i] == '\n'{
			height ++
		}
	}
	width := 0
	for i:=0; i<len(inputTrimmed); i++ {
		if inputTrimmed[i] == '\n'{
			break
		}
		width ++
	}

	widthStr := strconv.Itoa(width)
	heightStr := strconv.Itoa(height)

	matches := ""
	if inputTrimmed == TrimNewlines(QuadA(width, height)) {
		matches += "[quadA] [" + widthStr + "] [" + heightStr + "]"
	}
	if inputTrimmed == TrimNewlines(QuadB(width, height)) {
		if matches != "" {
			matches += " || "
		}
		matches += "[quadB] [" + widthStr + "] [" + heightStr + "]"
	}
	if inputTrimmed == TrimNewlines(QuadC(width, height)) {
		if matches != "" {
			matches += " || "
		}
		matches += "[quadC] [" + widthStr + "] [" + heightStr + "]"
	}
	if inputTrimmed == TrimNewlines(QuadD(width, height)) {
		if matches != "" {
			matches += " || "
		}
		matches += "[quadD] [" + widthStr + "] [" + heightStr + "]"
	}
	if inputTrimmed == TrimNewlines(QuadE(width, height)) {
		if matches != "" {
			matches += " || "
		}
		matches += "[quadE] [" + widthStr + "] [" + heightStr + "]"
	}
	print(matches)

}