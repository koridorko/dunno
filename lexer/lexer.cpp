#include "lexer.hpp"
#include <cctype>
#include <cstdio>
#include <istream>
#include <stdexcept>
#include <string>
#include <unordered_map>

/// helping map for knowing the keywods
///
inline static const std::unordered_map<std::string, KeyWordType> KEYWORDS = {
    {"do",     KeyWordType::KEYWORD_TYPE_DO},
    {"else",     KeyWordType::KEYWORD_TYPE_ELSE},
    {"end",      KeyWordType::KEYWORD_TYPE_END},
    {"function", KeyWordType::KEYWORD_TYPE_FUNCTION},
    {"global",   KeyWordType::KEYWORD_TYPE_GLOBAL},
    {"if",       KeyWordType::KEYWORD_TYPE_IF},
    {"integer",  KeyWordType::KEYWORD_TYPE_INTERGER},
    {"local",    KeyWordType::KEYWORD_TYPE_LOCAL},
    {"nil",      KeyWordType::KEYWORD_TYPE_NIL},
    {"double",   KeyWordType::KEYWORD_TYPE_DOUBLE},
    {"return",   KeyWordType::KEYWORD_TYPE_RETURN},
    {"string",   KeyWordType::KEYWORD_TYPE_STRING},
    {"then",     KeyWordType::KEYWORD_TYPE_THEN},
    {"while",    KeyWordType::KEYWORD_TYPE_WHILE},
    {"boolean",  KeyWordType::KEYWORD_TYPE_BOOLEAN},
    {"true",     KeyWordType::KEYWORD_TYPE_TRUE},
    {"false",    KeyWordType::KEYWORD_TYPE_FALSE},
};

Lexer::Lexer(std::istream& input) 
    : inputFile(input)
{ }


bool isWhiteSpace(const char c) {
    return c == '\t' || c == '\r' || c == ' ';
}


std::string createErrorMessage(const int line, char c) {
    std::string result;
    result += "Invalid char literal: ";
    result += c;
    result += " read on line: ";
    result += std::to_string(line);

    return result;
}


Token Lexer::getToken(){
    Token token = Token{};
    FSMState state = FSMState::STATE_START;
    std::string tokenContent;

    while (true) {
        /// variable where the input char will be read
        char c = inputFile.get();
        /// reading into the c

        switch (state) {
            case FSMState::STATE_START:
                if (isWhiteSpace(c)) {
                    continue;
                } else if (c == '\n') {
                    FileLine++;
                    continue;
                } else if (c == '#') {
                    token.type = TokenType::TOKEN_TYPE_STRING_LENGTH;
                    token.LineNumber = FileLine;
                    return token;
                } else if (c == '+'){
                    token.type = TokenType::TOKEN_TYPE_PLUS;
                    token.LineNumber = FileLine;
                    return token;
                } else if (c == '(') {
                    token.type = TokenType::TOKEN_TYPE_LEFT_BRACKET;
                    token.LineNumber = FileLine;
                    return token;
                } else if (c == ')') {
                    token.type = TokenType::TOKEN_TYPE_RIGHT_BRACKET;
                    token.LineNumber = FileLine;
                    return token;
                } else if (c == '[') {
                    token.type = TokenType::TOKEN_TYPE_LEFT_ARR_BRACKET;
                    token.LineNumber = FileLine;
                    return token;
                } else if (c == ']') {
                    token.type = TokenType::TOKEN_TYPE_RIGHT_BRACKET;
                    token.LineNumber = FileLine;
                    return token;
                } else if (c == '*') {
                    token.type = TokenType::TOKEN_TYPE_MULTIPLY;
                    token.LineNumber = FileLine;
                    return token;
                } else if (c == ':'){
                    token.type = TokenType::TOKEN_TYPE_COLON;
                    token.LineNumber = FileLine;
                    return token;
                } else if (c == ',') {
                    token.type = TokenType::TOKEN_TYPE_COMMA;
                    token.LineNumber = FileLine;
                    return token;
                } else if (c == EOF) {
                    token.type = TokenType::TOKEN_TYPE_EOF;
                    token.LineNumber = FileLine;
                    return token;
                } else if (c == '~') {
                    state = FSMState::STATE_TILDE;
                } else if (c == '>') {
                    state = FSMState::STATE_GREATER_THEN;
                } else if (c == '<') {
                    state = FSMState::STATE_LESS_THEN;
                } else if (c == '-') {
                    state = FSMState::STATE_MINUS;
                } else if (c == '.') {
                    tokenContent += c;
                    state = FSMState::STATE_DOT; 
                } else if (c == '/') {
                    state = FSMState::STATE_DIVIDE;
                } else if (c == '=') {
                    state = FSMState::STATE_ASSIGN;
                } else if (c == '"') {
                    state = FSMState::STATE_STRING;
                } else if (std::isdigit(c)) {
                    tokenContent += c;
                    state = FSMState::STATE_INT;
                } else if (std::isalpha(c) || c == '_') {
                    tokenContent += c;
                    state = FSMState::STATE_KEYWORD_IDENTIF;
                } else {
                    /// unexpected char read
                    throw std::runtime_error(createErrorMessage(FileLine, c));
                }
                break;
            case FSMState::STATE_DOT:
                if (c == '.') {
                    token.type = TokenType::TOKEN_TYPE_CONCAT;
                    token.LineNumber = FileLine;
                    return token;
                } else if (std::isdigit(c)) {
                    tokenContent += c;
                    state = FSMState::STATE_DOUBLE;
                } else {
                    throw std::runtime_error(createErrorMessage(FileLine, c));
                }
                break;
            case FSMState::STATE_INT:
                if (c == '.'){
                    tokenContent += c;
                    state = FSMState::STATE_DOUBLE;
                } else if (std::isdigit(c)) {
                    tokenContent += c;
                    continue;
                } else {
                    // we ended with number reading, so we need to unread byte, and return int
                    // token
                    inputFile.unget();
                    // convert it to int
                    token.type = TokenType::TOKEN_TYPE_INTEGER;
                    token.val = std::stoi(tokenContent);
                    token.LineNumber = FileLine;
                    return token;
                }
                break;
            case FSMState::STATE_MINUS:
                if (c == '-') {
                    state = FSMState::STATE_COMMENT;
                } else {
                    inputFile.unget();
                    token.type = TokenType::TOKEN_TYPE_MINUS;
                    token.LineNumber = FileLine;
                    return token;
                }
                break;
            case FSMState::STATE_COMMENT:
                if (c == '\n') {
                    FileLine++;
                    state = FSMState::STATE_START;
                } else {
                    continue;
                }
                break;
            case FSMState::STATE_DIVIDE:
                if (c == '/') {
                    token.type = TokenType::TOKEN_TYPE_INT_DIVIDE;
                } else {
                    inputFile.unget();
                    token.type = TokenType::TOKEN_TYPE_DIVIDE;
                }
                token.LineNumber = FileLine;
                return token;
                break;
            case FSMState::STATE_ASSIGN:
                if (c == '=') {
                    token.type = TokenType::TOKEN_TYPE_IS_EQUAL;
                } else {
                    inputFile.unget();
                    token.type = TokenType::TOKEN_TYPE_ASSIGN;
                }
                token.LineNumber = FileLine;
                return token;
                break;
            case FSMState::STATE_TILDE:
                if (c == '=') {
                    token.type = TokenType::TOKEN_TYPE_NOT_EQUAL;
                    token.LineNumber = FileLine;
                    return token;
                } else {
                    throw std::runtime_error(createErrorMessage(FileLine, c));
                }
                break;
            case FSMState::STATE_STRING:
                if (c == '"') {
                    token.type = TokenType::TOKEN_TYPE_STRING;
                    token.val = tokenContent;
                    token.LineNumber = FileLine;
                    return token;
                } else {
                    tokenContent += c;
                }
                break;
            case FSMState::STATE_KEYWORD_IDENTIF:
                if (std::isalpha(c) || c == '_' || std::isdigit(c)) {
                    tokenContent += c;
                } else {
                    // we will unget char, determine if keywod or identifier and return
                    inputFile.unget();
                    auto keyword = KEYWORDS.find(tokenContent);
                    if (keyword != KEYWORDS.end()) {
                        // means it is keyword
                        // we need to treat bolean values separately
                        if (keyword->second == KeyWordType::KEYWORD_TYPE_TRUE
                            || keyword->second == KeyWordType::KEYWORD_TYPE_FALSE) {
                             token.type = TokenType::TOKEN_TYPE_BOOLEAN;
                             token.val = keyword->first == "true" ? true : false;
                             token.LineNumber = FileLine;
                             return token;
                        } else {
                            token.type = TokenType::TOKEN_TYPE_KEYWORD;
                            token.val = keyword->second;
                        }
                    } else {
                        // it is identifier
                        token.type = TokenType::TOKEN_TYPE_IDENTIFIER;
                        token.val = tokenContent;
                    }
                    token.LineNumber = FileLine;
                    return token;
                }
                break;
            case FSMState::STATE_DOUBLE:
                if (std::isdigit(c)) {
                    tokenContent += c;
                } else {
                    inputFile.unget();
                    token.type = TokenType::TOKEN_TYPE_NUMBER_DOUBLE;
                    token.LineNumber = FileLine;
                    double float_val = std::stod(tokenContent);
                    token.val = float_val;
                    return token;
                }
                break;
            case FSMState::STATE_LESS_THEN:
                if (c == '=') {
                    token.type = TokenType::TOKEN_TYPE_LESS_EQUAL_THAN;
                } else {
                    inputFile.unget();
                    token.type = TokenType::TOKEN_TYPE_LESS_THAN;
                }
                token.LineNumber = FileLine;
                return token;
                break;
            case FSMState::STATE_GREATER_THEN:
                if (c == '=') {
                    token.type = TokenType::TOKEN_TYPE_GREATER_EQUAL_THAN;
                } else {
                    inputFile.unget();
                }
                token.LineNumber = FileLine;
                return token;
            }
        }
}
