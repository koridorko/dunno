package lexer

import (
	"bufio"
	"os"
	"strings"
)

type Lexer struct {
	// we will add some file reader here
	// it will contain method for next_token
	FileReader *bufio.Reader
	CurrLine   int
}

func isDigit(b byte) bool {
	// Funtion to determine whether read byte is numerical character
	return b >= '0' && b <= '9'
}

func isAlpha(b byte) bool {
	// determines whether the byte is alpha numeric charecters
	return (b >= 'a' && b <= 'z') ||
		(b >= 'A' && b <= 'Z')
}

func isWhiteSpace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\r'
}

func NewLexer(inputFileName *os.File) *Lexer {
	l := &Lexer{CurrLine: 1, FileReader: bufio.NewReader(inputFileName)}
	return l
}

func (lexer *Lexer) getToken() Token {
	var token Token
	dynamicString := strings.Builder
	state := STATE_START
	var b byte
	var err error

	// INFO: we will read every token in infinite loop
	for {
		b, err = lexer.FileReader.ReadByte()
		if err != nil {
			// we could not read byte, this means something went wrong and we exit with error
			os.Exit(1)
		}
		switch state {
		case STATE_START:
			if isWhiteSpace(b) {
				continue
			} else if b == '#' {
				token.Type = TOKEN_TYPE_STRING_LENGTH
				return token
			} else if b == '+' {
				token.Type = TOKEN_TYPE_PLUS
				return token
				//TODO: let's continue tomorrow, but this is the gist
			}

		}

	}

}
