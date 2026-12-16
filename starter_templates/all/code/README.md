This is a starting point for {{language_name}} solutions to the
["Build Your Own Tokenizer" Challenge](https://codecrafters.io/challenges/tokenizer-pilot-2).

After the last base stage, the learner's program is a command-line tokenizer
that's compatible with tiktoken. `encode` turns text into its UTF-8 bytes. It
splits the text into pieces with GPT-2's or GPT-4's pattern, merges each piece
by rank from a `.tiktoken` ranks file and prints the token ids. With
`--encoding cl100k_base` and the real ranks file, it gives the same ids as
tiktoken. It refuses `<|endoftext|>` unless `--allowed-special all` is passed.
`decode` turns ids back into bytes and text, and replaces invalid UTF-8 with
U+FFFD.

**Note**: If you're viewing this repo on GitHub, head over to
[codecrafters.io](https://codecrafters.io) to try the challenge.

# Passing the first stage

The entry point for your program is in `{{ user_editable_file }}`. Study and
uncomment the relevant code, and then run the command below to execute the tests
on our servers:

```sh
codecrafters submit
```

That's all!

# Stage 2 & beyond

Note: This section is for stages 2 and beyond.

1. Ensure you have `{{ required_executable }}` installed locally
1. Run `./your_program.sh` to run your program, which is implemented in
   `{{ user_editable_file }}`.{{# language_is_rust }} This command compiles your
   Rust project, so it might be slow the first time you run it. Subsequent runs
   will be fast.{{/ language_is_rust}}
1. Run `codecrafters submit` to submit your solution to CodeCrafters. Test
   output will be streamed to your terminal.
