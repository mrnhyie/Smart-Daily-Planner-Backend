package models

type Password struct {
	Raw       string
	Encrypted string
	Type      PasswordType
}
