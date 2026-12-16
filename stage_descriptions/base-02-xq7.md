In this stage, you'll add support for the `decode` command and for text that isn't ASCII.

### UTF-8

So far, every character you've encoded was one byte. Most characters aren't ASCII, though, and need more than one byte.

[Unicode](https://en.wikipedia.org/wiki/Unicode) gives every character a number, its code point. Code points are written as `U+` followed by the number in [hexadecimal](https://en.wikipedia.org/wiki/Hexadecimal). For example, `é` is `U+00E9`, the number `233`, and `日` is `U+65E5`. [UTF-8](https://www.rfc-editor.org/rfc/rfc3629) is the most common way to store code points as bytes. It uses one byte for ASCII characters and two to four bytes for the rest.

This matters because tiktoken's tokens are made of bytes, not characters. A tokenizer that works on bytes can encode any text, in any language, with only 256 starting tokens.

For example, `é` takes two bytes, `日` takes three and `👋` takes four:

| Character | Code point | UTF-8 bytes |
|---|---|---|
| `h` | `U+0068` | `104` |
| `é` | `U+00E9` | `195 169` |
| `日` | `U+65E5` | `230 151 165` |
| `👋` | `U+1F44B` | `240 159 145 139` |

So `encode` prints one token for each UTF-8 byte, not for each character:

```bash
$ ./your_program.sh encode héllo
104 195 169 108 108 111
```

Notice that `héllo` has five characters but six tokens. Printing the code point `233` for `é` would be wrong.

### The `decode` Command

The `decode` command does the opposite of `encode`. It takes token ids as arguments and prints the text they stand for:

```bash
$ ./your_program.sh decode 104 195 169
hé
```

Your program must:

1. Turn each id into its byte. For now, each token is one byte, and the id is the byte's value.
2. Join all the bytes together.
3. Decode the joined bytes as UTF-8, and print the text on one line.

Notice that `195` and `169` only make sense together. Turning each byte into a character of its own gives `hÃ©`, not `hé`.

### Invalid Bytes

Some byte sequences aren't valid UTF-8. For example, `195` starts a two-byte character, so `104 195` ends halfway through one. tiktoken's `decode` doesn't fail on these. It replaces them with the [replacement character](https://en.wikipedia.org/wiki/Specials_(Unicode_block)#Replacement_character) `�` (`U+FFFD`):

```bash
$ ./your_program.sh decode 104 195
h�
```

A character that's cut off becomes one `�`, not one for each of its bytes. For example, `230 151` is the start of `日` without its last byte:

```bash
$ ./your_program.sh decode 104 105 230 151 32 121 111 117
hi� you
```

A character ends early when the next byte can't continue it. Then that next byte starts again on its own. For example, `195` promises one more byte, but `230` can't be that byte. So `104 195 230 151 105` has two cut-off characters, `195` and then `230 151`:

```bash
$ ./your_program.sh decode 104 195 230 151 105
h��i
```

Notice that there are two `�`, one for each cut-off character, not one for the whole run of bad bytes.

### Tests

The tester will execute your program like this:

```bash
$ ./your_program.sh encode héllo
```

It will expect `104 195 169 108 108 111`. It will then run `encode` on text with a random word, characters of three bytes, such as `日本`, and an emoji of four bytes, such as `👋`.

Next, it will run `decode` on these ids:

```bash
$ ./your_program.sh decode 104 195 169
```

It will expect `hé`. It will also run `decode` on the bytes of random text with characters of more than one byte, and on `104 195`. Next, it will run `decode` on a random word followed by a cut-off character of three bytes and another word, and on `104 195 230 151 105`.

The tester will verify that:

- Your program exits with code `0`.
- `encode` prints one token id for each UTF-8 byte of the text, separated by single spaces.
- `decode` prints the text that the joined bytes decode to.
- Invalid bytes become `�`, with one `�` for each cut-off character, even when two are in a row.

The tester takes exactly one trailing newline off what `decode` prints, so print the text with a newline after it.

### Notes

{{#lang_is_python}}
- In Python, `text.encode("utf-8")` gives the UTF-8 bytes, and [`bytes.decode("utf-8", errors="replace")`](https://docs.python.org/3/library/stdtypes.html#bytes.decode) decodes them with replacement characters, as tiktoken does.
- If your `encode` already uses `text.encode("utf-8")`, it may already handle characters of more than one byte.
{{/lang_is_python}}
{{#lang_is_go}}
- In Go, a string's bytes are already its UTF-8 encoding. No standard function replaces invalid bytes the way tiktoken does. [`strings.ToValidUTF8`](https://pkg.go.dev/strings#ToValidUTF8) gives one `�` for a whole run of bad bytes, so two cut-off characters in a row become one `�`. A loop over [`utf8.DecodeRune`](https://pkg.go.dev/unicode/utf8#DecodeRune) gives one `�` for each byte of a cut-off character. Read the bytes a character's first byte promises, and write one `�` when they stop early.
- If your `encode` already loops over the string's bytes, it may already handle characters of more than one byte.
{{/lang_is_go}}
