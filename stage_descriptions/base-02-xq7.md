In this stage, you'll add support for the `decode` command and for text that isn't ASCII.

### UTF-8

So far, every character you've encoded was one byte. Characters that aren't ASCII need more.

[Unicode](https://en.wikipedia.org/wiki/Unicode) gives every character a number, its code point. Code points are written as `U+` followed by the number in [hexadecimal](https://en.wikipedia.org/wiki/Hexadecimal), such as `U+00E9` for `é`. [UTF-8](https://www.rfc-editor.org/rfc/rfc3629) is the most common way to store code points as bytes. It uses one byte for ASCII characters and two to four bytes for the rest.

This matters because tiktoken's tokens are made of bytes, so it can encode any text with only 256 starting tokens.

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

Notice that `héllo` has five characters but six tokens.

### The `decode` Command

The `decode` command does the opposite of `encode`. It takes token ids as arguments and prints the text they stand for:

```bash
$ ./your_program.sh decode 104 195 169
hé
```

Your program must:

1. Turn each id into its byte. For now, each token is one byte, and the id is the byte's value.
2. Join all the bytes together.
3. Decode the joined bytes as UTF-8, and print the text followed by a newline.

Notice that turning each byte into a character of its own gives `hÃ©`, not `hé`.

Keep any spaces at the start or end of the decoded text.

### Invalid Bytes

Some byte sequences aren't valid UTF-8. For example, `195` starts a two-byte character, so `104 195` ends halfway through one. tiktoken's `decode` doesn't fail on these. It replaces them with the [replacement character](https://en.wikipedia.org/wiki/Specials_(Unicode_block)#Replacement_character) `�` (`U+FFFD`):

```bash
$ ./your_program.sh decode 104 195
h�
```

Byte `255` is never part of UTF-8, so it always becomes `�`:

```bash
$ ./your_program.sh decode 104 105 255 111 107
hi�ok
```

A cut-off character becomes one `�`, not one per byte. For example, `230 151` is `日` without its last byte, so `104 105 230 151 32 121 111 117` decodes to `hi� you`.

A character ends early when the next byte can't continue it, and that byte starts over. For example, `195` promises one more byte, but `230` can't be that byte. So `104 195 230 151 105` has two cut-off characters, `195` and then `230 151`:

```bash
$ ./your_program.sh decode 104 195 230 151 105
h��i
```

### Tests

The tester will execute your program like this:

```bash
$ ./your_program.sh encode héllo
```

It will expect `104 195 169 108 108 111`. It will then run `encode` on a random word, characters of three bytes, such as `日本`, and an emoji.

Next, it will run `decode` on these ids:

```bash
$ ./your_program.sh decode 104 195 169
```

It will expect `hé`. It will also run `decode` on the bytes of:

- Random text with characters of two or three bytes.
- A random word, a space and an emoji of four bytes.
- A random word with spaces before and after it.

Next, it will run `decode` on invalid bytes:

- `104 195`, which should give `h�`.
- Two random words with byte `255` between them.
- A random word, a cut-off character of three bytes, a space and another word.
- `104 195 230 151 105`, which should give `h��i`.

The tester will verify that:

- Your program exits with code `0`.
- `encode` prints one token id for each UTF-8 byte of the text, separated by single spaces.
- `decode` prints the text that the joined bytes decode to, with spaces at either end kept.
- Invalid bytes become `�`, with one `�` for byte `255` and for each cut-off character, even when two are in a row.

The tester takes one trailing newline off the output, if there is one, before comparing. Print one after the text anyway, since decoded text can end with a newline of its own.

### Notes

{{#lang_is_python}}
- In Python, [`bytes.decode("utf-8", errors="replace")`](https://docs.python.org/3/library/stdtypes.html#bytes.decode) decodes bytes with replacement characters, as tiktoken does. If your `encode` uses `text.encode("utf-8")`, it already handles characters of more than one byte.
{{/lang_is_python}}
{{#lang_is_go}}
- In Go, no standard function replaces invalid bytes the way tiktoken does. [`strings.ToValidUTF8`](https://pkg.go.dev/strings#ToValidUTF8) gives one `�` for a whole run of bad bytes, and [`utf8.DecodeRune`](https://pkg.go.dev/unicode/utf8#DecodeRune) one for each byte. Read the bytes a character's first byte promises, and write one `�` when they stop early. The second byte's range also depends on the first. After `224`, it must be `160` to `191` ([RFC 3629](https://www.rfc-editor.org/rfc/rfc3629#section-4)), so `224 128` is two cut-off characters, `��`.
- A Go string's bytes are already its UTF-8 encoding, so `encode` can loop over them as they are.
{{/lang_is_go}}
