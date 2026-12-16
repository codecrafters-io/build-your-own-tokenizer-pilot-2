In this stage, you'll implement byte-pair encoding, so `encode` merges bytes into bigger tokens.

### Byte-Pair Encoding

So far, `encode` has printed one token per byte, and `decode` has read tokens of many bytes from a ranks file. That's the `.tiktoken` file passed with `--ranks`. Each of its lines is a token's bytes in [Base64](https://en.wikipedia.org/wiki/Base64), a space and the token's rank, which is also its id. Now `encode` will use the same file to produce those bigger tokens too.

[Byte-pair encoding](https://en.wikipedia.org/wiki/Byte-pair_encoding) (BPE) is the way tiktoken builds bigger tokens. It starts from single bytes and joins neighbouring pairs into bigger tokens, one pair at a time. Each join is called a merge.

The ranks in the file decide the order of the merges. A vocabulary's ranks come from training on lots of text. The most common pair got the first rank after the single bytes, then the next most common, and so on. So a token with a lower rank merges first.

### Merging Pairs

For example, here are the tokens of more than one byte in a ranks file:

```
256 "tt"
257 "bo"
258 "ttl"
259 "bott"
260 "le"
```

Here's how tiktoken encodes `bottle` with it. Each step looks at every pair of neighbouring parts, and merges the pair whose joined bytes have the lowest rank:

```
b o t t l e    # pairs in the file: bo (257), tt (256), le (260). Merge tt.
b o tt l e     # pairs in the file: bo (257), ttl (258), le (260). Merge bo.
bo tt l e      # pairs in the file: bott (259), ttl (258), le (260). Merge ttl.
bo ttl e       # no joined pair is in the file. Stop.
```

The result is three tokens: `bo` (`257`), `ttl` (`258`) and `e`. In this file, `e` has rank `10`, so the output is `257 258 10`.

Notice that `bott` and `le` are in the file, but they aren't used. Merging `ttl` first used up the `tt`. Taking the longest token that matches, or merging the leftmost pair in the file, would give `bott le` instead.

Your program must:

1. Split the text's UTF-8 bytes into parts of one byte each.
2. Join each pair of neighbouring parts, and look the joined bytes up in the ranks file.
3. If none of them is in the file, stop.
4. Merge the pair with the lowest rank into one part, and go back to step 2.
5. Print the rank of each part, in order.

A word that's itself in the file merges all the way into one token.

### Ties

Two pairs can join into the same bytes, so they have the same rank. Then the leftmost pair merges first. For example, if `bb` is in the file and `bbb` isn't, `bbb` becomes `bb` followed by `b`, not `b` followed by `bb`.

For this stage, you only need to merge single words, so the whole text is one sequence of parts. We'll get to splitting text into pieces in later stages.

### Tests

The tester will write a ranks file with a random name, and execute your program like this:

```bash
$ ./your_program.sh encode --ranks /tmp/tokenizer-411136980/orange.tiktoken copper
```

The file's tokens of more than one byte merge `copper` into one token, so the expected output is its rank, such as `262`.

It will then write a new ranks file for each of these cases, and run `encode` with it:

- A random word whose tokens change if you merge in another order than lowest rank first.
- Three of the same letter, such as `bbb`, with two of that letter in the file and three not.

Each word is lowercase, with no spaces. The tester will verify that:

- Your program exits with code `0`.
- `encode` prints the ranks that merging lowest rank first gives, separated by single spaces.
- On a tie, the leftmost pair merges first.

### Notes

- Merge one pair at a time, then look at every pair again. Some BPE code, such as GPT-2's original `encoder.py`, merges every copy of a pair at once, which can give other tokens.
- Without `--ranks`, `encode` should keep printing each byte's value, as earlier stages did. That's what merging gives with only the 256 single bytes in the vocabulary.
- tiktoken uses a faster merge for pieces of 100 bytes or more. Every test input here is short, so a loop over every pair is fast enough.
