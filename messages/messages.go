package messages

// General
const (
	PressEnterExit = "Press Enter to exit..."
)

// Startup / CLI
const (
	WordListNotFound = "Word list file not found."
	MissingArgument  = "Please provide a number as command line argument"
	InvalidArgument  = "Invalid command-line argument. Please launch with a valid number."
	InvalidWordNum   = "Invalid word number."
)

// Login
const (
	EnterUsername = "Enter your username: "
)

// Game start
const (
	WelcomeMessage = "Welcome to Wordle! Guess the 5-letter word."
	EnterGuess     = "Enter your guess:  "
)

// Guess validation
const (
	GuessLengthError   = "Your guess must be exactly %d letters long."
	GuessLettersError  = "Your guess must only contain lowercase letters."
	GuessNotInList     = "Word not in list. Please enter a valid word."
	AttemptsRemaining  = "Attempts remaining: %d"
	RemainLettersHeader = "Remaining letters:"
)

// Game results
const (
	Congrats = "Congratulations! You've guessed the word correctly."
	GameOver = "Game over. The correct word was: %s"
)

// Stats
const (
	AskShowStats = "Do you want to see your stats? (yes/no): "
	StatsHeader  = "Stats for %s:"
	GamesPlayed  = "Games played: %d"
	GamesWon     = "Games won: %d"
	AvgAttempts  = "Average attempts per game: %.2f"
)