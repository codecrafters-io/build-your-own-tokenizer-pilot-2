In this stage, you'll add support for the `encode` command, which prints one token per byte.

### Tokens

Language models like GPT-4 don't read text. They read lists of numbers. A tokenizer is the program that turns text into those numbers, called tokens, and back again. Each token has a number of its own, its id. In this challenge, you'll build your own version of [tiktoken](https://github.com/openai/tiktoken), OpenAI's tokenizer.

### Text as Bytes

Computers store text as bytes, numbers from `0` to `255`. In [ASCII](https://en.wikipedia.org/wiki/ASCII) text, each character is one byte. For example, `h` is `104` and a space is `32`.

The simplest tokenizer makes each byte its own token, and uses the byte's value as its id. For example, `hello` is five tokens:

```bash
$ ./your_program.sh encode hello
104 101 108 108 111
```

Notice that `l` appears twice, so `108` does too. Spaces and punctuation are bytes as well:

```bash
$ ./your_program.sh encode 'hi there'
104 105 32 116 104 101 114 101
```

Characters you can't see are bytes too. For example, a tab is byte `9`. Keep every byte exactly as it is in the text, even several spaces in a row.

Your program must:

1. Read the text from the argument after `encode`.
2. Print the value of each of its bytes, separated by single spaces, on one line.

For this stage, you only need to handle ASCII text. We'll get to other characters and bigger tokens in later stages.

### Tests

The tester will execute your program like this:

```bash
$ ./your_program.sh encode hello
```

It will expect this output:

```
104 101 108 108 111
```

It will then run `encode` on a sentence with random words, punctuation, two spaces in a row and a trailing space. Next, it will run `encode` on random words separated by tabs and spaces. It will also run `encode` on empty text:

```bash
$ ./your_program.sh encode ''
```

The tester will verify that:

- Your program exits with code `0`.
- It prints the token ids on one line, separated by single spaces.
- There's one token for each byte of the text, every space and tab included.
- Empty text gives an empty line.
