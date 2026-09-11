#include <fstream>
#include <iostream>
#include <string_view>
#include "lexer/lexer.hpp"

constexpr int ERROR_NO_SOURCE_FILE = 42;
constexpr int ERROR_COULD_NOT_OPEN_FILE = 41;

int main(int argc, char** argv){
    if (argc < 2) {
        std::cerr << "You need to add source file to parse" << "\n"; 
        return ERROR_NO_SOURCE_FILE;
    } 

    std::string filepath =  argv[1];
    std::cerr << "Compilig file: " << filepath << "\n";
    
    // opening source file
    std::ifstream file(filepath);
    
    if (!file.is_open()) {
        std::cerr << "Could not open file: " << filepath << "\n";
        return ERROR_COULD_NOT_OPEN_FILE;
    }

    Lexer l = Lexer(file);

    while (true) {
        Token tok = l.getToken();
        if (tok.type == TokenType::TOKEN_TYPE_EOF) {
            std::cout << "EOF \n";
            break;
        }
        std::cout << tok.type << "\n";

    }


    return 0;
}
