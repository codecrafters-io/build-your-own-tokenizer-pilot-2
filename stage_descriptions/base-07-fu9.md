In this stage, you'll add support for special tokens like `<|endoftext|>`, and the `--allowed-special` flag.

### Special Tokens

So far, every token has come from the ranks file. A special token is a token that isn't in the ranks file. Each one marks a boundary that ordinary text can't. For example, `<|endoftext|>` marks where one document ends and the next begins.

Each encoding lists its own special tokens, with their ids. These are [`cl100k_base`'s](https://github.com/openai/tiktoken/blob/main/tiktoken_ext/openai_public.py):

- `<|endoftext|>`: `100257`
- `<|fim_prefix|>`: `100258`
- `<|fim_middle|>`: `100259`
- `<|fim_suffix|>`: `100260`
- `<|endofprompt|>`: `100276`

The `fim` tokens are for fill-in-the-middle, where a model writes the text that goes between a prefix and a suffix.

Notice that these ids come after the ranks file's last rank, `100255`. A special token is always one token, however many bytes its text has.

### Refusing Special Tokens

Special tokens change how a model behaves, so they can be used to trick it. Text from a user can contain `<|endoftext|>` as ordinary characters. If a tokenizer turned that into the special token, the user could make a model think the document had ended. So by default, tiktoken's `encode` refuses text that contains a special token, and raises an error.

The `--allowed-special all` flag tells your program that the text is trusted. Then each special token in the text becomes its id:

```bash
$ ./your_program.sh encode --encoding cl100k_base --ranks cl100k_base.tiktoken --allowed-special all 'hello <|endoftext|>'
15339 220 100257
```

Notice that the space before `<|endoftext|>` is a token of its own, `220`. The text between special tokens is encoded as before, with the pattern and the ranks file.

Without the flag, the same text is an error:

```bash
$ ./your_program.sh encode --encoding cl100k_base --ranks cl100k_base.tiktoken 'hello <|endoftext|>'
Encountered text corresponding to disallowed special token '<|endoftext|>'
```

With `--encoding cl100k_base`, your program's `encode` must:

1. Look for any of `cl100k_base`'s special tokens in the text.
2. If it finds one and `--allowed-special all` wasn't passed, print an error that names the special token, and exit with a non-zero code.
3. Otherwise, encode the text before, between and after special tokens as before, and print each special token's id in its place. A special token that appears twice gives its id twice.

### Decoding Special Tokens

`decode` turns a special token's id back into its text:

```bash
$ ./your_program.sh decode --encoding cl100k_base --ranks cl100k_base.tiktoken 15339 100257
hello<|endoftext|>
```

`decode` never refuses special tokens, so it doesn't need `--allowed-special`.

For this stage, you only need `--allowed-special all` and the default. tiktoken can also allow a chosen list of special tokens, but no stage uses that.

### Tests

The tester will write the real `cl100k_base.tiktoken` file, and execute your program like this:

```bash
$ ./your_program.sh encode --encoding cl100k_base --ranks /tmp/tokenizer-3730179724/cl100k_base.tiktoken --allowed-special all 'hello <|endoftext|>'
```

It will expect `15339 220 100257`. It will then run the same command on:

- `<|endoftext|>` followed by a space, which should give `100257 220`.
- `<|endoftext|><|endoftext|>`, which should give `100257 100257`.
- Random words and a newline mixed with all five special tokens. Some of them come right after a word, and some right after each other.

Next, it will run `encode` without `--allowed-special` on:

- `hello <|endoftext|>`.
- A random word with `<|endoftext|>` right after it, such as `river<|endoftext|>`.
- Two random words around one of the other four special tokens, picked at random.

It will then run `decode` on `15339 100257`, and on the ids of random words mixed with all five special tokens.

The tester will verify that:

- With `--allowed-special all`, `encode` prints each special token's id in its place, and exits with code `0`.
- Without it, your program exits with a non-zero code, and its stdout or stderr names the special token it found.
- `decode` prints each special token's text in its place.

### Notes

- Handle every special token in the list, not only `<|endoftext|>`. Check `<|endofprompt|>` in particular: its id is `100276`, not `100261`.
- The error message only has to name the special token. tiktoken's own message starts with `Encountered text corresponding to disallowed special token`, followed by the token.
