# a894dsp-util

This is a command-line utility for working with `a894dsp` data files (`.clh`).

## Features

- Show settings from a `.clh` file.
- Create a new `.clh` file with default settings.
- Replace EQ settings in a `.clh` file with settings from a REW (Room EQ Wizard) file.

## Installation

To build the utility, run the following command from the project root directory:

```sh
go build -o a894dsp-util ./cmd/a894dsp-util
```

## Usage

### show

Displays the settings from a `.clh` file in a human-readable format.

```sh
./a894dsp-util show <file.clh>
```

**Example:**
```sh
./a894dsp-util show 'test1#Mark#Mark.clh'
```

### create

Creates a new `.clh` file with default settings.

```sh
./a894dsp-util create <file.clh>
```

**Example:**
```sh
./a894dsp-util create default.clh
```

### replace

Replaces the EQ settings (Frequency, Gain, Q) in an input `.clh` file with new settings from a REW file and saves the result to a new `.clh` file.

```sh
./a894dsp-util replace <input.clh> <rew_file.txt> <output.clh>
```

**Arguments:**
- `<input.clh>`: The source `.clh` file.
- `<rew_file.txt>`: The REW file containing the new EQ settings.
- `<output.clh>`: The destination file for the modified settings.

**Example:**
```sh
./a894dsp-util replace 'test1#Mark#Mark.clh' my_eq_settings.txt 'test1#Mark#Mark-mod.clh'
```

## REW File Format

The REW file should be a text file containing EQ settings for one or more channels. The channels are separated by `## CH<number>`.

- Each channel starts with a `## CH<number>` header (e.g., `## CH1`).
- The lines following the channel header contain the EQ settings for that channel.
- The parser expects the following columns, separated by spaces or tabs:
  1. `Number`
  2. `Enabled`
  3. `Control`
  4. `Type`
  5. `Frequency(Hz)`
  6. `Gain(dB)`
  7. `Q`
- The parser only considers lines where the `Type` is `PK`.
- For each channel specified in the REW file, all 31 of its EQ bands in the `.clh` file are first reset to their default values. Then, the new settings from the REW file are applied to the corresponding bands.

## Example REW file:

```
## CH1

Configurable_PEQ
Number	Enabled	Control	Type	Frequency(Hz)	Gain(dB)	Q	Bandwidth(Hz)	TargetT60(ms)	
1	True	Auto	PK	802	5.2	7.50	106.9	
2	True	Auto	PK	847	-3.2	5.00	169.4	
...

## CH2

Configurable_PEQ
Number	Enabled	Control	Type	Frequency(Hz)	Gain(dB)	Q	Bandwidth(Hz)	TargetT60(ms)	
1	True	Auto	PK	758	-2.8	3.92	193.4	
...
```

## Test Scenario

This scenario demonstrates how to use the `a894dsp-util` to create a default `.clh` file, apply EQ settings from an example REW file, and then verify the changes.

1.  **Build the utility:**
    ```sh
    go build -o a894dsp-util ./cmd/a894dsp-util
    ```

2.  **Create example files:**
    -   Create an `examples` directory:
        ```sh
        mkdir examples
        ```
    -   Create `examples/rew_example.txt` with the REW file content provided above.

3.  **Create a default `.clh` file:**
    ```sh
    ./a894dsp-util create examples/default.clh
    ```
    This will create `examples/default.clh` with all settings at their default values. You can inspect its content:
    ```sh
    ./a894dsp-util show examples/default.clh
    ```
    Expected output will show EQ bands with `Gain=0.00 dB`, `Freq` based on index (e.g., `20 Hz` for EQ 1, `25 Hz` for EQ 2, etc.), and `Q=2.00`.

4.  **Apply REW settings to the default file:**
    ```sh
    ./a894dsp-util replace examples/default.clh examples/rew_example.txt examples/mod.clh
    ```
    This command will take `examples/default.clh`, apply the EQ settings defined in `examples/rew_example.txt`, and save the result to `examples/mod.clh`. Channels specified in `rew_example.txt` will have their EQ bands updated, and any bands not specified in REW for those channels will revert to default. Other channels will remain at default.

5.  **Verify the modified file:**
    ```sh
    ./a894dsp-util show examples/mod.clh
    ```
    You should see the EQ settings for CH1, CH2, CH3, CH4, CH5, and CH6 updated according to `rew_example.txt`. For instance, CH1's EQ 1 should show `Gain=5.20 dB, Freq=802 Hz, Q=7.50`. Channels not present in the `rew_example.txt` will retain their default settings.