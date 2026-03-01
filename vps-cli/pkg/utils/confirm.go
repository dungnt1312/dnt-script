package utils

import (
	"github.com/AlecAivazis/survey/v2"
)

func Confirm(message string) bool {
	result := false
	prompt := &survey.Confirm{
		Message: message,
		Default: false,
	}
	_ = survey.AskOne(prompt, &result)
	return result
}

func ConfirmWithDefault(message string, defaultValue bool) bool {
	result := defaultValue
	prompt := &survey.Confirm{
		Message: message,
		Default: defaultValue,
	}
	_ = survey.AskOne(prompt, &result)
	return result
}

func PromptInput(message string, required bool) string {
	var result string
	prompt := &survey.Input{
		Message: message,
	}
	if err := survey.AskOne(prompt, &result, survey.WithValidator(func(val interface{}) error {
		if required && val.(string) == "" {
			return fmt.Errorf("this field is required")
		}
		return nil
	})); err != nil {
		return ""
	}
	return result
}

func PromptPassword(message string) string {
	var result string
	prompt := &survey.Password{
		Message: message,
	}
	_ = survey.AskOne(prompt, &result)
	return result
}

func Select(message string, options []string) string {
	var result string
	prompt := &survey.Select{
		Message: message,
		Options: options,
	}
	_ = survey.AskOne(prompt, &result)
	return result
}
