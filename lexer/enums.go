package lexer

// INFO: all types of tokens, that we can return
type TokenType int

const (
	/// those 2 will have pretty weird states
	TOKEN_TYPE_IDENTIFIER TokenType = iota
	TOKEN_TYPE_KEYWORD

	TOKEN_TYPE_STRING        // String
	TOKEN_TYPE_STRING_LENGTH // "#"
	TOKEN_TYPE_INTEGER       // Integer
	TOKEN_TYPE_NUMBER_DOUBLE // Double
	TOKEN_TYPE_BOOLEAN       // Boolean

	TOKEN_TYPE_MINUS      // "-"
	TOKEN_TYPE_PLUS       // "+"
	TOKEN_TYPE_MULTIPLY   // "*"
	TOKEN_TYPE_DIVIDE     // "/"
	TOKEN_TYPE_INT_DIVIDE // "//"
	TOKEN_TYPE_ASSIGN     // "="

	TOKEN_TYPE_IS_EQUAL           // "=="
	TOKEN_TYPE_NOT_EQUAL          // "~="
	TOKEN_TYPE_LESS_THAN          // "<"
	TOKEN_TYPE_LESS_EQUAL_THAN    // "<="
	TOKEN_TYPE_GREATER_THAN       // ">"
	TOKEN_TYPE_GREATER_EQUAL_THAN // ">="

	TOKEN_TYPE_LEFT_BRACKET      // "("
	TOKEN_TYPE_RIGHT_BRACKET     // ")"
	TOKEN_TYPE_LEFT_ARR_BRACKET  //"["
	TOKEN_TYPE_RIGHT_ARR_BRACKET //"]"
	TOKEN_TYPE_COLON             // ":"
	TOKEN_TYPE_CONCAT            // ".."
	TOKEN_TYPE_COMMA             // ","

	TOKEN_TYPE_EOL // End of line
	TOKEN_TYPE_EOF // End of file
)

// INFO: enum for every keyWord that our language contains
type KeywordType int

const (
	KEYWORD_TYPE_DO KeywordType = iota
	KEYWORD_TYPE_ELSEIF
	KEYWORD_TYPE_ELSE
	KEYWORD_TYPE_END
	KEYWORD_TYPE_FUNCTION
	KEYWORD_TYPE_GLOBAL
	KEYWORD_TYPE_IF
	KEYWORD_TYPE_INTERGER
	KEYWORD_TYPE_LOCAL
	KEYWORD_TYPE_NIL
	KEYWORD_TYPE_DOUBLE
	KEYWORD_TYPE_RETURN
	KEYWORD_TYPE_STRING
	KEYWORD_TYPE_THEN
	KEYWORD_TYPE_WHILE
	KEYWORD_TYPE_BOOLEAN
	KEYWORD_TYPE_AND
	KEYWORD_TYPE_OR
	KEYWORD_TYPE_NOT
	KEYWORD_TYPE_TRUE
	KEYWORD_TYPE_FALSE
)

var KewordMap = map[string]KeywordType{
	"do":       KEYWORD_TYPE_DO,
	"else":     KEYWORD_TYPE_ELSE,
	"end":      KEYWORD_TYPE_END,
	"function": KEYWORD_TYPE_FUNCTION,
	"global":   KEYWORD_TYPE_GLOBAL,
	"if":       KEYWORD_TYPE_IF,
	"integer":  KEYWORD_TYPE_INTERGER,
	"local":    KEYWORD_TYPE_LOCAL,
	"nil":      KEYWORD_TYPE_NIL,
	"double":   KEYWORD_TYPE_DOUBLE,
	"return":   KEYWORD_TYPE_RETURN,
	"string":   KEYWORD_TYPE_STRING,
	"then":     KEYWORD_TYPE_THEN,
	"while":    KEYWORD_TYPE_WHILE,
}

type TokenValue struct {
	// INFO: it would be great to use union, but I think for now we can have all the values, and
	// access them depending on tokenType
	Int     int
	Double  float64
	Str     string
	Bool    bool
	KeyWord KeywordType
	Name    string // this is name of the identifier
}

// INFO: as we will do the scanning, we will emmit tokens with values and types, from which
// we will build AST
type Token struct {
	Type TokenType
	Val  TokenValue
	// line number where token lives in source code
	// useful for later error exits
	Line int
}

type FSMState int

// INFO: those are states of the FSM implemented as switch
// providing lexical analysis for our language
// I just made teal a bit simpler (no exponential doubles, no block comments...)
const (
	STATE_START FSMState = iota
	STATE_KEYWORD_IDENTIF
	STATE_STRING

	STATE_INT
	STATE_DOT
	STATE_DOUBLE

	STATE_COMMENT

	STATE_MINUS
	STATE_DIVIDE
	STATE_INT_DIVIDE

	STATE_ASSIGN

	STATE_TILDE
	STATE_NOT_EQUAL
	STATE_LESS_THEN
	STATE_LESS_EQUAL_THEN
	STATE_GREATER_THEN
	STATE_GREATER_EQUAL_THEN

	STATE_LEFT_BRACKET
	STATE_RIGHT_BRACKET
)
