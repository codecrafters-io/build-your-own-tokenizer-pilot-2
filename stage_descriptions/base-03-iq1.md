In this stage, you'll add support for the `--ranks` flag, which loads a vocabulary from a file.

### Vocabularies

So far, every token has been one byte, and its id has been the byte's value. Real tokenizers also have tokens of many bytes, such as a whole word. Fewer, bigger tokens let a language model read more text at once.

A tokenizer's vocabulary is the list of every token it knows. Each token is a sequence of bytes with an id of its own. GPT-4's vocabulary, `cl100k_base`, has 100,256 of them. For example, `hello` is token `15339`, and `" world"`, with its leading space, is token `1917`.

### The Ranks File

tiktoken stores a vocabulary in a ranks file, with the `.tiktoken` extension. Here are the first lines of `cl100k_base.tiktoken`:

```
IQ== 0
Ig== 1
Iw== 2
```

Each line is one token:

1. The token's bytes, written in [Base64](https://en.wikipedia.org/wiki/Base64).
2. A space.
3. The token's rank, a number. A token's id is its rank.

For example, `IQ==` is Base64 for the byte `!`, so `!` has rank `0`. Further down the same file, `aGVsbG8=` is Base64 for `hello`:

```
aGVsbG8= 15339
```

Notice that `!` doesn't have rank `33`, its byte value. A ranks file can give a single byte any rank, so your program can't assume the default ids from earlier stages. Ranks also set the order in which bytes are joined into bigger tokens. We'll get to that in later stages.

### Decoding With a Ranks File

The `--ranks` flag passes the path of a ranks file to your program:

```bash
$ ./your_program.sh decode --ranks cl100k_base.tiktoken 15339 1917
hello world
```

With `--ranks`, `decode` must:

1. Read the ranks file, and Base64-decode each line's token.
2. Look up each id's bytes in the file.
3. Join all the bytes together, and decode them as UTF-8, as before.

A token can hold part of a character. For example, `안` is the three bytes `236 149 136`. In `cl100k_base`, token `31495` holds the first two and token `230` holds the last one:

```bash
$ ./your_program.sh decode --ranks cl100k_base.tiktoken 31495 230
안
```

This is why you join the bytes of every token before you decode them. Decoding `31495` on its own gives `�`, since its bytes are a cut-off character.

For this stage, you only need `--ranks` for `decode`. Without `--ranks`, your program should keep using each byte's value as its id.

### Tests

The tester will write a ranks file with a random name, and execute your program like this:

```bash
$ ./your_program.sh decode --ranks /tmp/tokenizer-3996216710/blueberry.tiktoken 135 259 157 260
```

The file has the 256 single bytes, each with a random rank below `256`. It also has tokens of more than one byte, made from random words, with ranks from `256` up. Its lines are in a random order. The ids above stand for `s`, `ilver`, a single space and `silver`, so the expected output is `silver silver`.

It will then run `decode` on single bytes that spell a random word with punctuation. Next, it will run `decode` on two tokens: one that ends partway through a character, and one that holds the rest of it. It will also run `decode` on the first of those tokens without the second, followed by a space and a word. That leaves the character cut off, so it should become `�`.

The tester will verify that:

- Your program exits with code `0`.
- `decode` looks up every id in the ranks file, including ids below `256`.
- The output is the text that all the tokens' joined bytes decode to, with `�` for invalid bytes, as before.

### Notes

- Ranks files can be large. `cl100k_base.tiktoken` is about 1.7 MB, so read it once, not once for each id.
{{#lang_is_python}}
- In Python, [`base64.b64decode()`](https://docs.python.org/3/library/base64.html#base64.b64decode) turns a Base64 string into bytes.
{{/lang_is_python}}
{{#lang_is_go}}
- In Go, [`base64.StdEncoding.DecodeString()`](https://pkg.go.dev/encoding/base64#Encoding.DecodeString) turns a Base64 string into bytes.
{{/lang_is_go}}
