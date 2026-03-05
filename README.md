# kood/Wordle

A command-line implementation of the popular **Wordle** game written in Go. The game allows players to guess a secret 5-letter word with up to six attempts, providing color-coded feedback for each guess.

---

## Table of Contents

- [Overview](#overview)
- [Game Rules](#game-rules)
- [User Interaction](#user-interaction)
- [Data Management](#data-management)
- [Project Structure](#project-structure)
- [How to Run](#how-to-run)
- [License](#license)

---

## Overview

The goal of this project is to create a fully functional Wordle clone that runs in the terminal. The game provides feedback on guesses using ANSI color codes:

- <span style="color:green; background-color:black">**Green**</span>: Correct letter in the correct position
- <span style="color:yellow; background-color:black">**Yellow**</span>: Correct letter in the wrong position
- <span style="color:white; background-color:black">**White**</span>: Incorrect letter

Players can track their stats across games, including games played, games won, and average attempts per game.

---

## Game Rules

1. The secret word is always **5 letters long**.
2. The player has **6 attempts** to guess the word.
3. After each guess:
   - Correct letters in the correct position are shown in <span style="color:green; background-color:black">**green**</span>.
   - Correct letters in the wrong position are shown in <span style="color:yellow; background-color:black">**yellow**</span>.
   - Incorrect letters are shown in <span style="color:white; background-color:black">**white**</span>.
4. The game displays:
   - Feedback for the current guess
   - Remaining letters (A-Z) that have not been guessed incorrectly
   - Remaining number of attempts
5. If the player fails to guess the word after six attempts, the correct word is revealed.

---

## User Interaction

- Launch the game from the command line with the index of the word in the word list:

```bash
go run . 10
```

- User is prompted for their username:

```
Enter your username:
```

- Game starts with a welcome message:

```
Welcome to Wordle! Guess the 5-letter word.
Enter your guess:
```

- After each guess, feedback is displayed, e.g.:

```
Feedback: G R E E N
Remaining letters: A B C D F H I J K L M N O P Q S T U V W X Y Z
Attempts remaining: 4
Enter your guess:
```

- After the game, the player is asked if they want to view their stats:

```
Do you want to see your stats? (yes/no):
```

- If yes, stats are shown:

```
Stats for <username>:
Games played: 3
Games won: 2
Average attempts per game: 4.33
Press Enter to exit...
```

## Data Management

- The word list is read from wordle-words.txt.

- - Must not be pushed to the repository. Include it in .gitignore.

- - If the file is missing, the game handles it gracefully.

- Statistics are stored in stats.csv with columns:

```
username,secret word,number of attempts,win/loss
```

- Stats persist across games.

- stats.csv should also be included in .gitignore.

## Project Structure

```
koodWordle
├── main.go           // Entry point, processes arguments, starts game
├── game/             // Game logic and mechanics
│   └── game.go       // Core game functionality and feedback generation
├── io/               // Input/output operations
│   └── io.go
├── messages/         // Operations with text
│   └── messages.go   // File store all text messages for user
└── model/            // Data structures
    └── user.go       // User entity and statistics tracking
```

## How to Run

1. Clone the repository:

```
git clone <repo-url>
cd koodWordle
```

2. Ensure "wordle-words.txt" is placed in the project root. Can be found [HERE](https://gist.github.com/dracos/dd0668f281e685bad51479e5acaadb93)

3. Run the game with the index of the secret word:

```
go run . 10
```

4. Follow the prompts in the terminal.

## License

This project is licensed under the MIT License.
