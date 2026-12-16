In this stage, you'll split text into pieces before merging, using GPT-2's regular expression.

### Pieces

So far, `encode` has merged the whole text as one sequence of bytes, with [byte-pair encoding](https://en.wikipedia.org/wiki/Byte-pair_encoding). In longer text, a merge could cross words and give tokens such as `o w`.

tiktoken avoids this by first splitting the text into pieces, a step called pre-tokenization. Each piece is merged on its own, so no token crosses from one piece into another.

For example, suppose a ranks file has `e b` at rank `257`, before the tokens for `jungle` (`262`) and `" butter"` (`268`). Merging `jungle butter` as one sequence would use `e b`. Split first, the pieces are `jungle` and `" butter"`:

```bash
$ ./your_program.sh encode --ranks mango.tiktoken 'jungle butter'
262 268
```

Notice that the space belongs to the start of `" butter"`, not the end of `jungle`.

### GPT-2's Pattern

tiktoken splits text with a [regular expression](https://en.wikipedia.org/wiki/Regular_expression), called the pattern. Each match, from left to right, is one piece. tiktoken calls a pattern and the ranks file it goes with an [encoding](https://github.com/openai/tiktoken/blob/main/tiktoken_ext/openai_public.py), and stores the pattern as its `pat_str`. GPT-2's encoding is named `r50k_base`, and this is its pattern:

```
'(?:[sdmt]|ll|ve|re)| ?\p{L}++| ?\p{N}++| ?[^\s\p{L}\p{N}]++|\s++$|\s+(?!\S)|\s
```

At each position, the first alternative that matches wins. In the table, quotes show where an alternative starts with a space followed by `?`, an optional space.

| Alternative | Matches |
|---|---|
| `'(?:[sdmt]\|ll\|ve\|re)` | A lowercase contraction: `'s`, `'d`, `'m`, `'t`, `'ll`, `'ve` or `'re` |
| `" ?\p{L}++"` | A run of letters |
| `" ?\p{N}++"` | A run of digits or other number characters |
| `" ?[^\s\p{L}\p{N}]++"` | A run of anything else, such as punctuation |
| `\s++$` | Whitespace at the end of the text |
| `\s+(?!\S)` | A run of whitespace, except the last character before a non-space |
| `\s` | One whitespace character |

`\p{L}` is any [Unicode letter](https://www.regular-expressions.info/unicode.html), including `é` and `日`. `\p{N}` is any character that's a number, including `²` and `½`, not only the digits `0` to `9`. The `++` is a [possessive quantifier](https://www.regular-expressions.info/possessive.html). Unlike a plain `+`, it never gives back characters it matched to let the rest of the pattern match.

For example, `it's 42!` becomes `"it"`, `"'s"`, `" 42"` and `"!"`. Watch for these splits too:

- A space joins the punctuation after it. `summer . otter` becomes `"summer"`, `" ."` and `" otter"`.
- Contractions only match in lowercase. `TUNNEL'D rocket` becomes `"TUNNEL"`, `"'"`, `"D"` and `" rocket"`.
- A number keeps characters like `¹`. `marble 5¹ silver` becomes `"marble"`, `" 5¹"` and `" silver"`.

In a run of spaces before a word, the last space joins the word. So `hello   world`, with three spaces, becomes `"hello"`, `"  "` and `" world"`.

Your program must:

1. Split the text into pieces with GPT-2's pattern.
2. Merge each piece's UTF-8 bytes on its own, as before.
3. Print every piece's tokens, in order, on one line.

For this stage, `encode` always uses GPT-2's pattern. We'll get to other patterns in later stages.

### Tests

The tester will write a ranks file with a random name, and execute your program like this:

```bash
$ ./your_program.sh encode --ranks /tmp/tokenizer-790070612/banana.tiktoken 'cobalt bottle'
```

That file has a token that crosses the space between the two random words, with a lower rank than the words' own tokens.

It will then write a new ranks file for each of these, and run `encode` with it:

- A random word with a contraction, a space, a random number and punctuation, such as `marble't 38!`.
- Two random words with a run of three or more spaces between them.
- Two random words around a number that ends in a character like `¹` or `½`, such as `marble 5¹ silver`.
- Two random words with punctuation between them, after a space, such as `summer . otter`.
- A random word and a contraction, both in capitals, then another word, such as `TUNNEL'D rocket`.
- Random text with capitals, letters that aren't ASCII, a contraction, a long number, punctuation, a newline, a run of spaces and a trailing space.

The tester logs the pieces GPT-2's pattern gives before each run. The tester will verify that:

- Your program exits with code `0`.
- `encode` prints the tokens that GPT-2's pattern and lowest-rank merging give, with no token crossing from one piece into another.

### Notes

{{#lang_is_python}}
- Python's built-in `re` module doesn't support `\p{L}`. Use the [`regex`](https://pypi.org/project/regex/) package, which is already in your `pyproject.toml`. Its `regex.findall()` returns every piece.
{{/lang_is_python}}
{{#lang_is_go}}
- Go's standard `regexp` doesn't support lookahead such as `(?!\S)`. Use [`regexp2`](https://pkg.go.dev/github.com/dlclark/regexp2), which is already in your `go.mod`. It doesn't accept possessive quantifiers, so write each `++` as `+`. That gives the same pieces here.
{{/lang_is_go}}
