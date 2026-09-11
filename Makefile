CXX = g++

CXXFLAGS = -std=c++23 -Wall -Wextra -Wpedantic -MMD -MP

# final binary filename
TARGET = my_compiler

# all source files
SRCS = main.cpp lexer/lexer.cpp
# Changing .cpp as .o objects
OBJS = $(SRCS:.cpp=.o)

# dependencies
DEPS = $(OBJS:.o=.d)

# default
all: $(TARGET)

# linking
$(TARGET): $(OBJS)
	$(CXX) $(CXXFLAGS) -o $@ $^

# compiling
%.o: %.cpp
	$(CXX) $(CXXFLAGS) -c $< -o $@

-include $(DEPS)

# clean
clean:
	rm -f $(OBJS) $(DEPS) $(TARGET)

