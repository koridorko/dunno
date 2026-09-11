
#pragma once
#include <string>
#include <iostream>
#include <variant>

enum class TokenType {
    /// Types of tokens we will have
	TOKEN_TYPE_IDENTIFIER,
	TOKEN_TYPE_KEYWORD,

	TOKEN_TYPE_STRING,        // String
	TOKEN_TYPE_STRING_LENGTH, // "#"
	TOKEN_TYPE_INTEGER,       // Integer
	TOKEN_TYPE_NUMBER_DOUBLE, // Double
	TOKEN_TYPE_BOOLEAN,       // Boolean

	TOKEN_TYPE_MINUS,      // "-"
	TOKEN_TYPE_PLUS,       // "+"
	TOKEN_TYPE_MULTIPLY,   // "*"
	TOKEN_TYPE_DIVIDE,    // "/"
	TOKEN_TYPE_INT_DIVIDE, // "//"
	TOKEN_TYPE_ASSIGN,     // "="

	TOKEN_TYPE_IS_EQUAL,           // "=="
	TOKEN_TYPE_NOT_EQUAL,          // "~="
	TOKEN_TYPE_LESS_THAN,          // "<"
	TOKEN_TYPE_LESS_EQUAL_THAN,    // "<="
	TOKEN_TYPE_GREATER_THAN,       // ">"
	TOKEN_TYPE_GREATER_EQUAL_THAN, // ">="

	TOKEN_TYPE_LEFT_BRACKET,      // "("
	TOKEN_TYPE_RIGHT_BRACKET,     // ")"
	TOKEN_TYPE_LEFT_ARR_BRACKET,  //"["
	TOKEN_TYPE_RIGHT_ARR_BRACKET, //"]"
	TOKEN_TYPE_COLON,             // ":"
	TOKEN_TYPE_CONCAT,            // ".."
	TOKEN_TYPE_COMMA,             // ","

	TOKEN_TYPE_EOL, // End of line
	TOKEN_TYPE_EOF, // End of file
};


/// easier debug outputs:
inline std::ostream& operator<<(std::ostream& os, TokenType type) {
    switch (type) {
        case TokenType::TOKEN_TYPE_IDENTIFIER:         return os << "IDENTIFIER";
        case TokenType::TOKEN_TYPE_KEYWORD:            return os << "KEYWORD";
        case TokenType::TOKEN_TYPE_STRING:             return os << "STRING";
        case TokenType::TOKEN_TYPE_STRING_LENGTH:      return os << "STRING_LENGTH (#)";
        case TokenType::TOKEN_TYPE_INTEGER:            return os << "INTEGER";
        case TokenType::TOKEN_TYPE_NUMBER_DOUBLE:      return os << "NUMBER_DOUBLE";
        case TokenType::TOKEN_TYPE_BOOLEAN:            return os << "BOOLEAN";
        
        case TokenType::TOKEN_TYPE_MINUS:              return os << "MINUS (-)";
        case TokenType::TOKEN_TYPE_PLUS:               return os << "PLUS (+)";
        case TokenType::TOKEN_TYPE_MULTIPLY:           return os << "MULTIPLY (*)";
        case TokenType::TOKEN_TYPE_DIVIDE:             return os << "DIVIDE (/)";
        case TokenType::TOKEN_TYPE_INT_DIVIDE:         return os << "INT_DIVIDE (//)";
        case TokenType::TOKEN_TYPE_ASSIGN:             return os << "ASSIGN (=)";
        
        case TokenType::TOKEN_TYPE_IS_EQUAL:           return os << "IS_EQUAL (==)";
        case TokenType::TOKEN_TYPE_NOT_EQUAL:          return os << "NOT_EQUAL (~=)";
        case TokenType::TOKEN_TYPE_LESS_THAN:          return os << "LESS_THAN (<)";
        case TokenType::TOKEN_TYPE_LESS_EQUAL_THAN:    return os << "LESS_EQUAL_THAN (<=)";
        case TokenType::TOKEN_TYPE_GREATER_THAN:       return os << "GREATER_THAN (>)";
        case TokenType::TOKEN_TYPE_GREATER_EQUAL_THAN: return os << "GREATER_EQUAL_THAN (>=)";
        
        case TokenType::TOKEN_TYPE_LEFT_BRACKET:       return os << "LEFT_BRACKET ( ()";
        case TokenType::TOKEN_TYPE_RIGHT_BRACKET:      return os << "RIGHT_BRACKET ( ) )";
        case TokenType::TOKEN_TYPE_LEFT_ARR_BRACKET:   return os << "LEFT_ARR_BRACKET ([)";
        case TokenType::TOKEN_TYPE_RIGHT_ARR_BRACKET:  return os << "RIGHT_ARR_BRACKET (])";
        case TokenType::TOKEN_TYPE_COLON:              return os << "COLON (:)";
        case TokenType::TOKEN_TYPE_CONCAT:             return os << "CONCAT (..)";
        case TokenType::TOKEN_TYPE_COMMA:              return os << "COMMA (,)";
        
        case TokenType::TOKEN_TYPE_EOL:                return os << "EOL";
        case TokenType::TOKEN_TYPE_EOF:                return os << "EOF";
    }
    return os << "--------------";
}


enum class KeyWordType {
    /// Types of the keywords our language will have
	KEYWORD_TYPE_DO,
	KEYWORD_TYPE_ELSEIF,
	KEYWORD_TYPE_ELSE,
	KEYWORD_TYPE_END,
	KEYWORD_TYPE_FUNCTION,
	KEYWORD_TYPE_GLOBAL,
	KEYWORD_TYPE_IF,
	KEYWORD_TYPE_INTERGER,
	KEYWORD_TYPE_LOCAL,
	KEYWORD_TYPE_NIL,
	KEYWORD_TYPE_DOUBLE,
	KEYWORD_TYPE_RETURN,
	KEYWORD_TYPE_STRING,
	KEYWORD_TYPE_THEN,
	KEYWORD_TYPE_WHILE,
	KEYWORD_TYPE_BOOLEAN,
	KEYWORD_TYPE_AND,
	KEYWORD_TYPE_OR,
	KEYWORD_TYPE_NOT,
	KEYWORD_TYPE_TRUE,
	KEYWORD_TYPE_FALSE,
};


enum class FSMState {
    /// FSM states for lexical analyser
	STATE_START, 
	STATE_KEYWORD_IDENTIF,
	STATE_STRING,

	STATE_INT,
	STATE_DOT,
	STATE_DOUBLE,

	STATE_COMMENT,

	STATE_MINUS,
	STATE_DIVIDE,

	STATE_ASSIGN,

	STATE_TILDE,
	STATE_LESS_THEN,
	STATE_GREATER_THEN,
};

/// token value for the token type
using TokenValue = std::variant<
    std::monostate,
    int,            // for integer variables
    double,         // for floating numbers
    std::string,    // identifiers/strings
    bool,           // for boolean variables
    KeyWordType
>;

struct Token {
    /// type of the created token
    TokenType type;
    /// value is value of the token or empty (momostate)
    TokenValue val;

    // line number for better error values
    int LineNumber;
};


class Lexer {
    private:
        std::istream& inputFile;
        /// where in the source file lexer is
        int FileLine = 1;

    public:
        /// explicit used to stop type conversions
        explicit Lexer(std::istream&);
        Token getToken();
};

