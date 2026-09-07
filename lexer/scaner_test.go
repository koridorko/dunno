package lexer

import (
	"bufio"
	"strings"
	"testing"
)

func TestGetToken(t *testing.T) {
	// Definition of test cases
	tests := []struct {
		name         string
		input        string
		expectedType TokenType
		expectedLine int
		expectError  bool

		checkVal        bool
		expectedInt     int
		expectedDouble  float64
		expectedString  string
		expectedKeyword KeywordType
		expectedName    string
	}{
		{
			name:         "Plus operator",
			input:        "+",
			expectedType: TOKEN_TYPE_PLUS,
			expectedLine: 1,
			expectError:  false,
		},
		{
			name:         "Integer number",
			input:        "123",
			expectedType: TOKEN_TYPE_INTEGER,
			expectedLine: 1,
			expectError:  false,
			checkVal:     true,
			expectedInt:  123,
		},
		{
			name:           "Float double number",
			input:          "12.34",
			expectedType:   TOKEN_TYPE_NUMBER_DOUBLE,
			expectedLine:   1,
			expectError:    false,
			checkVal:       true,
			expectedDouble: 12.34,
		},
		{
			name:         "Newline increments line counter",
			input:        "\n+",
			expectedType: TOKEN_TYPE_PLUS,
			expectedLine: 2,
			expectError:  false,
		},
		{
			name:         "Invalid character",
			input:        "~a",
			expectedType: 0,
			expectedLine: 1,
			expectError:  true,
		},
		{
			name:         "Left  arr bracket",
			input:        "[",
			expectedType: TOKEN_TYPE_LEFT_ARR_BRACKET,
			expectedLine: 1,
			expectError:  false,
		},
		{
			name:           "float without 0.",
			input:          ".123456",
			expectedType:   TOKEN_TYPE_NUMBER_DOUBLE,
			expectedLine:   1,
			expectError:    false,
			checkVal:       true,
			expectedDouble: 0.123456,
		},
		{
			name:         "Invalid NEQ",
			input:        "!=",
			expectedLine: 1,
			expectError:  true,
		},
		{
			name:            "Test keyword while",
			input:           "while\n",
			expectedType:    TOKEN_TYPE_KEYWORD,
			expectedLine:    1,
			checkVal:        true,
			expectedKeyword: KEYWORD_TYPE_WHILE,
		},
		{
			name:         "Simple identifier",
			input:        "x",
			expectedType: TOKEN_TYPE_IDENTIFIER,
			expectedLine: 1,
			checkVal:     true,
			expectedName: "x",
		},
		{
			name:         "_ identifier",
			input:        "_x",
			expectedLine: 1,
			expectedType: TOKEN_TYPE_IDENTIFIER,
			checkVal:     true,
			expectedName: "_x",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// lexer with in memmory reader
			reader := bufio.NewReader(strings.NewReader(tt.input))
			l := &Lexer{
				FileReader: reader,
				CurrLine:   1,
			}

			tok, err := l.GetToken()

			if (err != nil) != tt.expectError {
				t.Fatalf("expected error: %v, got: %v", tt.expectError, err)
			}

			if !tt.expectError {
				if tok.Type != tt.expectedType {
					t.Errorf("expected type %v, got %v", tt.expectedType, tok.Type)
				}
				if tok.Line != tt.expectedLine {
					t.Errorf("expected line %d, got %d", tt.expectedLine, tok.Line)
				}
				if tt.checkVal {
					switch tok.Type {
					case TOKEN_TYPE_INTEGER:
						if tok.Val.Int != tt.expectedInt {
							t.Errorf("expected int val %d, got %d", tt.expectedInt, tok.Val.Int)
						}
					case TOKEN_TYPE_NUMBER_DOUBLE:
						if tok.Val.Double != tt.expectedDouble {
							t.Errorf("expected double val %f, got %f", tt.expectedDouble, tok.Val.Double)
						}
					case TOKEN_TYPE_STRING:
						if tok.Val.Str != tt.expectedString {
							t.Errorf("expected string val %q, got %q", tt.expectedString, tok.Val.Str)
						}
					case TOKEN_TYPE_KEYWORD:
						if tok.Val.KeyWord != tt.expectedKeyword {
							t.Errorf("expected keyword val %q, got %q", tt.expectedKeyword, tok.Val.KeyWord)
						}
					case TOKEN_TYPE_IDENTIFIER:
						if tok.Val.Name != tt.expectedName {
							t.Errorf("expected identifier name val %q, got %q", tt.expectedName, tok.Val.Name)
						}
					}
				}
			}
		})
	}
}
