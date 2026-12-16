In this stage, you'll implement byte-pair encoding, so `encode` merges bytes into bigger tokens.

### Byte-Pair Encoding

So far, only `decode` has used the ranks file passed with `--ranks`. Now `encode` will use it to build bigger tokens too.

[Byte-pair encoding](https://en.wikipedia.org/wiki/Byte-pair_encoding) (BPE) is the way tiktoken builds bigger tokens. It starts from single bytes and joins neighbouring pairs into bigger tokens, one pair at a time. Each join is called a merge.

The ranks decide the order of the merges. They come from training on lots of text, where the most common pairs got the lowest ranks. So a token with a lower rank merges first.

### Merging Pairs

For example, here are the tokens of more than one byte in a ranks file:

```
256 "tt"
257 "bo"
258 "ttl"
259 "bott"
260 "le"
```

Here's how tiktoken encodes `bottle` with it. Each step merges the neighbouring pair whose joined bytes have the lowest rank:

```
b o t t l e    # pairs in the file: bo (257), tt (256), le (260). Merge tt.
b o tt l e     # pairs in the file: bo (257), ttl (258), le (260). Merge bo.
bo tt l e      # pairs in the file: bott (259), ttl (258), le (260). Merge ttl.
bo ttl e       # no joined pair is in the file. Stop.
```

The result is three tokens: `bo` (`257`), `ttl` (`258`) and `e`. In this file, `e` has rank `10`, so the output is `257 258 10`.

Notice that `bott` and `le` are in the file but aren't used, since `ttl` used up the `tt` first. Taking the longest match, or merging the leftmost pair in the file, would give `bott le` instead.

Your program must:

1. Split the text's UTF-8 bytes into parts of one byte each.
2. Join each pair of neighbouring parts, and look the joined bytes up in the ranks file.
3. If none of them is in the file, stop.
4. Merge the pair with the lowest rank into one part, and go back to step 2.
5. Print the rank of each part, in order.

### Ties

Two pairs can join into the same bytes, so they have the same rank. Then the leftmost pair merges first. For example, if `gg` is in the file and `ggg` isn't, `ggg` becomes `gg` followed by `g`, not `g` followed by `gg`.

### Merging Bytes, Not Characters

Merging starts from bytes, so a token can hold part of a character. For example, `é` is the two bytes `195 169`. Suppose a ranks file has these tokens of more than one byte:

```
256 "f" + byte 195
257 "é"
258 "ca"
```

Here's how tiktoken encodes `café`, whose bytes are `c a f 195 169`:

```
c a f 195 169      # pairs in the file: ca (258), f+195 (256), é (257). Merge f+195.
c a f+195 169      # pairs in the file: ca (258). Merge ca.
ca f+195 169       # no joined pair is in the file. Stop.
```

Notice that `é` never becomes one token, since `f` + `195` has a lower rank and uses up the `195`. Starting from whole characters would give `ca`, `f` and `é` instead.

For this stage, you only need to merge single words, so the whole text is one sequence of parts. We'll get to splitting text into pieces in later stages.

### Tests

The tester will write a ranks file with a random name, and execute your program like this:

```bash
$ ./your_program.sh encode --ranks /tmp/tokenizer-1461587924/strawberry.tiktoken window
```

The file's tokens of more than one byte merge `window` into one token, so the expected output is its rank, such as `263`.

It will then write a new ranks file for each of these cases, and run `encode` with it:

- A random word whose tokens change if you merge in another order than lowest rank first.
- Three of the same letter, such as `ggg`, with two of that letter in the file and three not.
- A random word with characters of more than one byte, such as `привет`, where the lowest-rank tokens cut a character in two.

Each word is lowercase, with no spaces. The tester will verify that:

- Your program exits with code `0`.
- `encode` prints the ranks that merging lowest rank first gives, separated by single spaces.
- Merging starts from single bytes, not characters.
- On a tie, the leftmost pair merges first.

### Notes

- tiktoken's own encoder first checks whether the bytes it's about to merge are already one token, and only merges when they aren't. In a ranks file made by training, merging a token's bytes always gives that token, so skipping the check changes nothing.
- Without `--ranks`, `encode` should keep printing each byte's value, as earlier stages did. That's what merging gives with only the 256 single bytes in the vocabulary.
