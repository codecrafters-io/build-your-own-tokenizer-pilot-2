In this stage, you'll add support for the `--encoding` flag, and encode text exactly as GPT-4 does.

### Encodings

So far, your program has split text with GPT-2's pattern and merged it with whatever ranks file it was given. In tiktoken, a pattern and a ranks file belong together. tiktoken calls the pair an [encoding](https://github.com/openai/tiktoken/blob/main/tiktoken_ext/openai_public.py).

GPT-4's encoding is `cl100k_base`. Its ranks file, `cl100k_base.tiktoken`, goes with a pattern of its own. With GPT-2's pattern, the same file gives other tokens than GPT-4 gets. This is the first stage where your output must match tiktoken's on a real vocabulary.

The `--encoding` flag names the encoding, so your program can pick its pattern. `--ranks` still gives the path of the ranks file:

```bash
$ ./your_program.sh encode --encoding cl100k_base --ranks cl100k_base.tiktoken 'hello world'
15339 1917
```

Without `--encoding`, your program should keep using GPT-2's pattern.

### The `cl100k_base` Pattern

Like GPT-2's, this pattern is a [regular expression](https://en.wikipedia.org/wiki/Regular_expression). Each match, from left to right, is one piece, and each piece is merged on its own. tiktoken calls an encoding's pattern its `pat_str`. This is the `pat_str` of `cl100k_base`:

```
'(?i:[sdmt]|ll|ve|re)|[^\r\n\p{L}\p{N}]?+\p{L}++|\p{N}{1,3}+| ?[^\s\p{L}\p{N}]++[\r\n]*+|\s++$|\s*[\r\n]|\s+(?!\S)|\s
```

It works like GPT-2's pattern, with these differences:

- Contractions match in any case, because of `(?i:...)`. `O'DELL` splits into `"O"`, `"'D"` and `"ELL"`, where GPT-2's pattern gives `"O"`, `"'"` and `"DELL"`.
- A run of letters can start with one character that isn't a letter, digit or newline, not only a space. `(hello` is one piece.
- Numbers split into groups of one to three digits, with no space in front. `" 12345"` becomes `" "`, `"123"` and `"45"`. As before, `\p{N}` matches any number character, so `silver ² river` splits into `"silver"`, `" "`, `"²"` and `" river"`.
- Punctuation keeps the newlines that follow it. `hi!` followed by a newline gives the piece `"!\n"`.
- Whitespace that ends with a newline is a piece of its own, because of `\s*[\r\n]`.

Copy the whole pattern exactly, rather than changing GPT-2's pattern one rule at a time. A pattern that misses one of these differences still gives the right tokens for most text, so the mistake is easy to miss.

For example, here's how each pattern splits `(hello) 12345`:

| Pattern | Pieces |
|---|---|
| GPT-2 | `"("`, `"hello"`, `")"`, `" 12345"` |
| `cl100k_base` | `"(hello"`, `")"`, `" "`, `"123"`, `"45"` |

And `today`, then a newline, a space and another newline, is two pieces, `"today"` and `"\n \n"`:

```bash
$ ./your_program.sh encode --encoding cl100k_base --ranks cl100k_base.tiktoken $'today\n \n'
31213 27907
```

Your program must:

1. Read the `--encoding` flag, and use the `cl100k_base` pattern when it's `cl100k_base`.
2. Split the text with that pattern, and merge each piece with the ranks file, as before.

### Tests

The tester will write the real `cl100k_base.tiktoken` file, and execute your program like this:

```bash
$ ./your_program.sh encode --encoding cl100k_base --ranks /tmp/tokenizer-3493961270/cl100k_base.tiktoken 'hello world'
```

It will expect `15339 1917`.

It will then run `encode` the same way on each of these:

- `hello world!!!? (안녕하세요!) lol123 😉`, which should give `15339 1917 12340 30 320 31495 230 75265 243 92245 16715 28509 4513 57037`.
- Random text that starts with a capitalized contraction and a space, such as `DON'T Apple`. It also has numbers of four or more digits, letters that aren't ASCII, an emoji in brackets and newlines.
- `today`, then a newline, a space and another newline, which should give `31213 27907`.
- Two random words around a number character that isn't an ASCII digit, such as `silver ² river`.
- A capitalized word, a name with a contraction in capitals and another word, such as `Wizard O'Day banana`.

The tester will verify that:

- Your program exits with code `0`.
- `encode` prints the same token ids tiktoken gives with `cl100k_base`.

### Notes

- The ranks file has 100,256 tokens. Load it once for each run, not once for each piece.
{{#lang_is_go}}
- `regexp2` doesn't accept possessive quantifiers. Write `?+` as `?`, `++` as `+`, `{1,3}+` as `{1,3}` and `*+` as `*`.
{{/lang_is_go}}
- To compare with tiktoken yourself, run `tiktoken.get_encoding("cl100k_base").encode(text)` in Python with the [`tiktoken`](https://pypi.org/project/tiktoken/) package installed. Try text that exercises each difference above, such as `(hello) 12345`.
