# Word Game Challenge

This is the implementation for the Fleet Word Game challenge focusing on the backend perspective.

It doesn't change anything on the specifications requested in terms of ports, API paths and general dynamics. 
A few undefined aspects like messages on winning and error messages were added.

## How to run the tests?

```bash
$ go test
```

## How to play

First, let's start the service by running the script in `cmd` and run the `curl` requests three times.

```bash

# First terminal

$ go run cmd/main.go

2022/05/15 04:55:05 Starting server on http://localhost:1337
2022/05/15 04:55:13 [#1 - NEW GAME] Goal: TENDERFOOTISH, {ID:02166870-7c5e-4ef3-a26e-4320ebe3de65 Current:_____________ GuessesRemaining:13}
2022/05/15 04:55:15 [#2 - NEW GAME] Goal: BRACHYCEPHALIC, {ID:d61001c2-d9f2-4dfa-a5b5-41d204043044 Current:______________ GuessesRemaining:14}
2022/05/15 04:55:17 [#3 - NEW GAME] Goal: RECEIPTER, {ID:bd492cbf-d7b0-4af0-a86a-e05d979246eb Current:_________ GuessesRemaining:9}
...

# Second terminal

$ curl -s -XPOST localhost:1337/new | jq
{
  "id": "02166870-7c5e-4ef3-a26e-4320ebe3de65",
  "current": "_____________",
  "guesses_remaining": 13
}

$ curl -s -XPOST localhost:1337/new | jq
{
  "id": "d61001c2-d9f2-4dfa-a5b5-41d204043044",
  "current": "______________",
  "guesses_remaining": 14
}

$ curl -s -XPOST localhost:1337/new | jq
{
  "id": "bd492cbf-d7b0-4af0-a86a-e05d979246eb",
  "current": "_________",
  "guesses_remaining": 9
}
```

As we can see, the game #3 has the word `RECEIPTER` as the target. Let's make some good and bad guesses.

## A losing game

```bash
# Great, now we got two positions in this guess, we keep all our guesses remaining intact
$ curl -s -XPOST localhost:1337/guess -d'{"id": "bd492cbf-d7b0-4af0-a86a-e05d979246eb", "guess": "R"}' | jq
{
  "id": "bd492cbf-d7b0-4af0-a86a-e05d979246eb",
  "current": "R_______R",
  "guesses_remaining": 9
}

# R only worked in the past guess, now it is counted as a bad guess and we lost one attempt
$ curl -s -XPOST localhost:1337/guess -d'{"id": "bd492cbf-d7b0-4af0-a86a-e05d979246eb", "guess": "R"}' | jq
{
  "id": "bd492cbf-d7b0-4af0-a86a-e05d979246eb",
  "current": "R_______R",
  "guesses_remaining": 8
}

# E was another two-points win!
curl -s -XPOST localhost:1337/guess -d'{"id": "bd492cbf-d7b0-4af0-a86a-e05d979246eb", "guess": "E"}' | jq
{
  "id": "bd492cbf-d7b0-4af0-a86a-e05d979246eb",
  "current": "RE_E___ER",
  "guesses_remaining": 8
}

# Now let's fail the game by making a bunch of mistakes
$ curl -s -XPOST localhost:1337/guess -d'{"id": "bd492cbf-d7b0-4af0-a86a-e05d979246eb", "guess": "E"}' | jq
{
  "id": "bd492cbf-d7b0-4af0-a86a-e05d979246eb",
  "current": "RE_E___ER",
  "guesses_remaining": 7
}

$ curl -s -XPOST localhost:1337/guess -d'{"id": "bd492cbf-d7b0-4af0-a86a-e05d979246eb", "guess": "??"}' | jq
{
  "message": "Remember that your guess should be a letter"
}

$  curl -s -XPOST localhost:1337/guess -d'{"id": "bd492cbf-d7b0-4af0-a86a-e05d979246eb", "guess": "Y"}' | jq
{
  "id": "bd492cbf-d7b0-4af0-a86a-e05d979246eb",
  "current": "RE_E___ER",
  "guesses_remaining": 6
}

# After a while...

$ curl -s -XPOST localhost:1337/guess -d'{"id": "bd492cbf-d7b0-4af0-a86a-e05d979246eb", "guess": "Y"}' | jq
{
  "id": "bd492cbf-d7b0-4af0-a86a-e05d979246eb",
  "current": "RE_E___ER",
  "guesses_remaining": 0
}

$ curl -s -XPOST localhost:1337/guess -d'{"id": "bd492cbf-d7b0-4af0-a86a-e05d979246eb", "guess": "Y"}' | jq
{
  "message": "This game does no longer exist"
}
```

As we can see, after we exhausted our attempts, the game gets removed from our pool.

## A winning game

Let's play a game where we are actually going to win now.

```bash

$ go run cmd/main.go

2022/05/15 05:05:08 Starting server on http://localhost:1337
2022/05/15 05:05:19 [#4 - NEW GAME] Goal: PUBAL, {ID:3c3d49a4-6dd1-423a-b1e0-cd44dfa062db Current:_____ GuessesRemaining:5}


# This is a short one, let's win this one!

$ curl -s -XPOST localhost:1337/guess -d'{"id": "3c3d49a4-6dd1-423a-b1e0-cd44dfa062db", "guess": "P"}' | jq
{
  "id": "3c3d49a4-6dd1-423a-b1e0-cd44dfa062db",
  "current": "P____",
  "guesses_remaining": 5
}

$ curl -s -XPOST localhost:1337/guess -d'{"id": "3c3d49a4-6dd1-423a-b1e0-cd44dfa062db", "guess": "V"}' | jq
{
  "id": "3c3d49a4-6dd1-423a-b1e0-cd44dfa062db",
  "current": "PU___",
  "guesses_remaining": 4
}

$ curl -s -XPOST localhost:1337/guess -d'{"id": "3c3d49a4-6dd1-423a-b1e0-cd44dfa062db", "guess": "B"}' | jq
{
  "id": "3c3d49a4-6dd1-423a-b1e0-cd44dfa062db",
  "current": "PUB__",
  "guesses_remaining": 4
}

$ curl -s -XPOST localhost:1337/guess -d'{"id": "3c3d49a4-6dd1-423a-b1e0-cd44dfa062db", "guess": "A"}' | jq
{
  "id": "3c3d49a4-6dd1-423a-b1e0-cd44dfa062db",
  "current": "PUBA_",
  "guesses_remaining": 4
}

$ curl -s -XPOST localhost:1337/guess -d'{"id": "3c3d49a4-6dd1-423a-b1e0-cd44dfa062db", "guess": "L"}' | jq
{
  "id": "3c3d49a4-6dd1-423a-b1e0-cd44dfa062db",
  "current": "PUBAL",
  "guesses_remaining": 4,
  "status": "WON",
  "message": "Congrats! You guessed the word 'PUBAL' with only 4 guesses left!"
}

$ curl -s -XPOST localhost:1337/guess -d'{"id": "3c3d49a4-6dd1-423a-b1e0-cd44dfa062db", "guess": "L"}' | jq
{
  "message": "Sorry, this game does not exist!"
}
```

Now we won a game! And after that we saw how it got removed now that there is no longer anything to do with it.
