package lexer

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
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

func (lexer *Lexer) GetToken() (Token, error) {
	var token Token
	var dynamicString strings.Builder
	state := STATE_START
	var b byte
	var err error

	// INFO: we will read every token in infinite loop
	for {
		b, err = lexer.FileReader.ReadByte()
		if err != nil {
			if errors.Is(err, io.EOF) {
				// we don't do anything there
			} else {
				fmt.Fprintln(os.Stderr, "Error reading next byte of source file!")
				fmt.Fprintln(os.Stderr, "Source file read till line: ", lexer.CurrLine)
				return token, errors.New("Internal error")
			}
		}
		switch state {
		case STATE_START:
			if isWhiteSpace(b) {
				// we are kinda ignoring white spaces
				continue
			} else if b == '\n' {
				// we have this so later, when we are doing other analysis
				// and something is wrong, we can actually tell user on which line
				// also, handy here, when some token will be lexically not correct,
				// we can tell where
				lexer.CurrLine++
				continue
			} else if b == '#' {
				// we have operator for str len
				token.Type = TOKEN_TYPE_STRING_LENGTH
				token.Line = lexer.CurrLine
				return token, nil
			} else if b == '+' {
				// basic arithmetic plus, no overloads for now
				token.Type = TOKEN_TYPE_PLUS
				token.Line = lexer.CurrLine
				return token, nil
			} else if b == '(' {
				token.Type = TOKEN_TYPE_LEFT_BRACKET
				token.Line = lexer.CurrLine
				return token, nil
			} else if b == ')' {
				token.Type = TOKEN_TYPE_RIGHT_BRACKET
				token.Line = lexer.CurrLine
				return token, nil
			} else if b == '*' {
				token.Type = TOKEN_TYPE_MULTIPLY
				token.Line = lexer.CurrLine
				return token, nil
			} else if b == ':' {
				token.Type = TOKEN_TYPE_COLON
				token.Line = lexer.CurrLine
				return token, nil
			} else if b == ',' {
				token.Type = TOKEN_TYPE_COMMA
				token.Line = lexer.CurrLine
				return token, nil
			} else if b == '[' {
				token.Type = TOKEN_TYPE_LEFT_ARR_BRACKET
				token.Line = lexer.CurrLine
				return token, nil
			} else if b == ']' {
				token.Type = TOKEN_TYPE_RIGHT_ARR_BRACKET
				token.Line = lexer.CurrLine
				return token, nil
			} else if b == '~' {
				state = STATE_TILDE
			} else if b == '>' {
				state = STATE_GREATER_THEN
			} else if b == '<' {
				state = STATE_LESS_THEN
			} else if b == '-' {
				state = STATE_MINUS
			} else if b == '.' {
				// we are saving the "." in case it will be double, so we can change it then
				dynamicString.WriteByte(b)
				state = STATE_DOT
			} else if b == '/' {
				state = STATE_DIVIDE
			} else if b == '=' {
				state = STATE_ASSIGN
			} else if b == '"' {
				state = STATE_STRING
			} else if isDigit(b) {
				// we will keep it in dynamic string and on return convert
				dynamicString.WriteByte(b)
				state = STATE_INT
			} else if isAlpha(b) || b == '_' {
				dynamicString.WriteByte(b)
				state = STATE_KEYWORD_IDENTIF
			} else {
				token.Line = lexer.CurrLine
				return token, errors.New("ErrorLex")
			}
		case STATE_DOT:
			if b == '.' {
				token.Type = TOKEN_TYPE_CONCAT
				token.Line = lexer.CurrLine
				return token, nil
			} else if isDigit(b) {
				dynamicString.WriteByte(b)
				state = STATE_DOUBLE
			} else {
				token.Line = lexer.CurrLine
				return token, errors.New("ErrorLex")
			}
		case STATE_INT:
			if b == '.' {
				dynamicString.WriteByte(b)
				state = STATE_DOUBLE
			} else if isDigit(b) {
				dynamicString.WriteByte(b)
				continue
			} else {
				// we ended the number so we unread the byte in reader
				lexer.FileReader.UnreadByte()
				intValue, err := strconv.Atoi(dynamicString.String())
				if err != nil {
					return token, errors.New("Internal error")
				}
				token.Type = TOKEN_TYPE_INTEGER
				token.Val.Int = intValue
				token.Line = lexer.CurrLine
				return token, nil
			}
		case STATE_MINUS:
			if b == '-' {
				state = STATE_COMMENT
			} else {
				lexer.FileReader.UnreadByte()
				token.Type = TOKEN_TYPE_MINUS
				token.Line = lexer.CurrLine
				return token, nil
			}
		case STATE_COMMENT:
			if b == '\n' {
				lexer.CurrLine++
				state = STATE_START
			} else {
				continue
			}
		case STATE_DIVIDE:
			if b == '/' {
				token.Type = TOKEN_TYPE_INT_DIVIDE
			} else {
				lexer.FileReader.UnreadByte()
				token.Type = TOKEN_TYPE_DIVIDE
			}
			token.Line = lexer.CurrLine
			return token, nil
		case STATE_ASSIGN:
			if b == '=' {
				token.Type = TOKEN_TYPE_IS_EQUAL
				token.Line = lexer.CurrLine
			} else {
				lexer.FileReader.UnreadByte()
				token.Type = TOKEN_TYPE_ASSIGN
				token.Line = lexer.CurrLine
			}
			return token, nil
		case STATE_TILDE:
			if b == '=' {
				token.Type = TOKEN_TYPE_NOT_EQUAL
				token.Line = lexer.CurrLine
				return token, nil
			} else {
				token.Line = lexer.CurrLine
				return token, errors.New("ErrorLex")
			}
		case STATE_STRING:
			if b == '"' {
				token.Type = TOKEN_TYPE_STRING
				token.Val.Str = dynamicString.String()
				token.Line = lexer.CurrLine
				return token, nil
			} else {
				dynamicString.WriteByte(b)
			}
		case STATE_KEYWORD_IDENTIF:
			if isAlpha(b) || b == '_' || isDigit(b) {
				dynamicString.WriteByte(b)
				continue
			} else {
				lexer.FileReader.UnreadByte()
				val, ok := KewordMap[dynamicString.String()]
				if ok {
					// we know it is a keyword
					token.Type = TOKEN_TYPE_KEYWORD
					token.Line = lexer.CurrLine
					token.Val.KeyWord = val
				} else {
					// this is some identifier
					token.Type = TOKEN_TYPE_IDENTIFIER
					token.Line = lexer.CurrLine
					token.Val.Name = dynamicString.String()
				}
				return token, nil
			}
		case STATE_DOUBLE:
			if isDigit(b) {
				dynamicString.WriteByte(b)
			} else {
				lexer.FileReader.UnreadByte()
				token.Type = TOKEN_TYPE_NUMBER_DOUBLE
				token.Line = lexer.CurrLine
				token.Val.Double, err = strconv.ParseFloat(dynamicString.String(), 64)
				if err != nil {
					return token, errors.New("Internal error")
				}
				return token, nil
			}
		}
	}
}
