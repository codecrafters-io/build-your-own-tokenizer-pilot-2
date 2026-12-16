In this stage, you'll split text into pieces before merging, using GPT-2's regular expression.

### Pieces

So far, `encode` has merged the whole text as one sequence of bytes. That works for single words. In longer text, merges could cross from one word into the next, and give tokens such as `o w`, or `dog.` and `dog!` as well as `dog`.

tiktoken avoids this by first splitting the text into pieces, a step called pre-tokenization. Each piece is usually a word, a number, or a run of punctuation or spaces. It then merges each piece on its own, so no token ever crosses from one piece into another.

For example, suppose a ranks file, the `.tiktoken` file passed with `--ranks`, has `e b` at rank `257`, before the tokens for `jungle` (`262`) and `" butter"` (`268`). Merging `jungle butter` as one sequence would use `e b`, since its rank is lower. Split into pieces first, the text is `jungle` and `" butter"`:

```bash
$ ./your_program.sh encode --ranks mango.tiktoken 'jungle butter'
262 268
```

Notice that the space belongs to the start of `" butter"`, not the end of `jungle`.

### GPT-2's Pattern

tiktoken splits text with a [regular expression](https://en.wikipedia.org/wiki/Regular_expression), called the pattern. Each match of the pattern, from left to right, is one piece. This is GPT-2's pattern, the `pat_str` of tiktoken's [`r50k_base`](https://github.com/openai/tiktoken/blob/main/tiktoken_ext/openai_public.py) encoding:

```
'(?:[sdmt]|ll|ve|re)| ?\p{L}++| ?\p{N}++| ?[^\s\p{L}\p{N}]++|\s++$|\s+(?!\S)|\s
```

At each position, the first alternative that matches wins. Three alternatives start with a space followed by `?`, which makes the space optional. The table puts those three in quotes to show the space. The quotes aren't part of the pattern.

| Alternative | Matches |
|---|---|
| `'(?:[sdmt]\|ll\|ve\|re)` | A contraction: `'s`, `'d`, `'m`, `'t`, `'ll`, `'ve` or `'re` |
| `" ?\p{L}++"` | A run of letters, after an optional space |
| `" ?\p{N}++"` | A run of digits or other number characters, after an optional space |
| `" ?[^\s\p{L}\p{N}]++"` | A run of anything else, such as punctuation, after an optional space |
| `\s++$` | Whitespace at the end of the text |
| `\s+(?!\S)` | A run of whitespace, except the last character before a non-space |
| `\s` | One whitespace character |

`\p{L}` is any [Unicode letter](https://www.regular-expressions.info/unicode.html), including `é` and `日`, and `\p{N}` is any number. The `++` is a [possessive quantifier](https://www.regular-expressions.info/possessive.html). A plain `+` matches as many characters as it can, but if the rest of the pattern then fails, it gives some back and tries again. `++` keeps every character it matched and never retries.

For example, `it's 42!` becomes four pieces:

```
"it"  "'s"  " 42"  "!"
```

In a run of spaces before a word, the last space joins the word. For example, `hello   world`, with three spaces, becomes `"hello"`, `"  "` and `" world"`.

Your program must:

1. Split the text into pieces with GPT-2's pattern.
2. Merge each piece's UTF-8 bytes on its own, as before.
3. Print every piece's tokens, in order, on one line.

For this stage, `encode` always uses GPT-2's pattern. We'll get to other patterns in later stages.

### Tests

The tester will write a ranks file with a random name, and execute your program like this:

```bash
$ ./your_program.sh encode --ranks /tmp/tokenizer-2867215254/mango.tiktoken 'jungle butter'
```

That file has a token that crosses the space between the two random words, with a lower rank than the words' own tokens.

It will then write a new ranks file for each of these, and run `encode` with it:

- A random word with a contraction, a space, a random number and punctuation, such as `window'll 174,`.
- Two random words with a run of three or more spaces between them.
- Random text with capitals, letters that aren't ASCII, a contraction, a long number, punctuation, a newline, a run of spaces and a trailing space.

Each file has tokens that cross the boundaries between pieces. The tester will verify that:

- Your program exits with code `0`.
- `encode` prints the tokens that GPT-2's pattern and lowest-rank merging give.
- No token crosses from one piece into another.

### Notes

{{#lang_is_python}}
- Python's built-in `re` module doesn't support `\p{L}`. Use the [`regex`](https://pypi.org/project/regex/) package, which is already in your `pyproject.toml`. Its `regex.findall()` returns every piece.
{{/lang_is_python}}
{{#lang_is_go}}
- Go's standard `regexp` doesn't support lookahead such as `(?!\S)`. Use [`regexp2`](https://pkg.go.dev/github.com/dlclark/regexp2), which is already in your `go.mod`.
- `regexp2` doesn't accept possessive quantifiers. Write each `++` as `+`, which gives the same pieces for this pattern.
{{/lang_is_go}}
