package contacts

import "testing"

func TestValidateContact(t *testing.T) {
	valid := Input{Name: "Budi", Email: "budi@example.com", Subject: "Pertanyaan", Message: "Mohon informasi lebih lanjut."}
	if err := Validate(valid); err != nil {
		t.Fatalf("valid contact rejected: %v", err)
	}
	tests := []Input{valid, valid, valid, valid}
	tests[0].Name = " "
	tests[1].Email = "not an email"
	tests[2].Subject = ""
	tests[3].Message = string(make([]byte, 0))
	for index, input := range tests {
		if Validate(input) == nil {
			t.Fatalf("invalid contact %d accepted", index)
		}
	}
}
