package main

import (
	"errors"
	"fmt"
)

// BASIC ERROR HANDLING

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

func basicErrors() {
	result, err := divide(10, 2)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Result:", result)
	
	result, err = divide(10, 0)
	if err != nil {
		fmt.Println("Error:", err)
	}
}

// CUSTOM ERRORS

type ValidationError struct {
	Field string
	Value interface{}
	Msg   string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error on field '%s': %s (value: %v)", e.Field, e.Msg, e.Value)
}

func validateAge(age int) error {
	if age < 0 {
		return &ValidationError{
			Field: "age",
			Value: age,
			Msg:   "must be non-negative",
		}
	}
	if age > 150 {
		return &ValidationError{
			Field: "age",
			Value: age,
			Msg:   "unrealistic value",
		}
	}
	return nil
}

func customErrors() {
	err := validateAge(-5)
	if err != nil {
		fmt.Println(err)
	}
}

// ERROR WRAPPING

func readConfig() error {
	return errors.New("file not found")
}

func loadConfig() error {
	err := readConfig()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}
	return nil
}

func errorWrapping() {
	err := loadConfig()
	if err != nil {
		fmt.Println(err)
		
		// Unwrap
		unwrapped := errors.Unwrap(err)
		fmt.Println("Unwrapped:", unwrapped)
	}
}

// ERROR CHECKING

func errorChecking() {
	err1 := errors.New("not found")
	err2 := fmt.Errorf("resource not found: %w", err1)
	
	// Check if error is specific type
	if errors.Is(err2, err1) {
		fmt.Println("Error is 'not found'")
	}
	
	// Check error type
	var valErr *ValidationError
	err3 := validateAge(-1)
	if errors.As(err3, &valErr) {
		fmt.Println("Validation error on field:", valErr.Field)
	}
}

func main() {
	basicErrors()
	customErrors()
	errorWrapping()
	errorChecking()
}
