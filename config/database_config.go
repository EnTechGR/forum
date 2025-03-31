package config

const (
	// Username constraints
	MIN_USERNAME_LEN = 3
	MAX_USERNAME_LEN = 15
	
	// Password constraints
	PASSWORD_HASH_LEN = 60
)

// Define the categories to add
var Categories = []string {
	"General Discussion",
	"Programming",
	"Golang",
	"Web Development",
	"Database Systems",
	"DevOps",
	"Mobile Development",
	"Machine Learning",
	"Security",
	"Off-Topic",
}
