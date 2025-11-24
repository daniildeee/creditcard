# 💳 Credit Card Utility Tool

This command-line utility provides functionalities for **validating**, **generating**, and retrieving **information** for credit card numbers, as well as **issuing** new card numbers based on brand and issuer.

---

## 🚀 Usage

The program is executed using subcommands (`validate`, `generate`, `information`, `issue`).

### 1. `validate`

Validates one or more credit card numbers using the **Luhn Algorithm**. It handles various input formats, including removing spaces and supporting quotes/backslashes around card numbers in arguments.

* **Syntax (Direct Arguments):**
    ```bash
    ./creditcard validate <CARD_NUMBER_1> [CARD_NUMBER_2] ...
    ```
* **Syntax (Stdin):** Reads card numbers line by line from standard input.
    ```bash
    ./creditcard validate --stdin
    # Example: echo "4400430180300003 1234567890123456" | ./creditcard validate --stdin
    ```
* **Example (Direct Arguments):**
    ```bash
    ./creditcard validate 4400430180300003 4400 4301 8030 0004
    ```

---

### 2. `generate`

Generates valid credit card numbers based on a provided prefix/template, where `*` acts as a wildcard digit.

* **Syntax (Generate All):** Generates and prints all possible valid card numbers matching the template.
    ```bash
    ./creditcard generate <CARD_TEMPLATE>
    ```
* **Syntax (Pick One):** Generates all possible cards, but outputs only **one random** valid card number.
    ```bash
    ./creditcard generate --pick <CARD_TEMPLATE>
    ```
* **Example (Generate All):**
    ```bash
    ./creditcard generate 440043018030000*
    ```
* **Example (Pick One):**
    ```bash
    ./creditcard generate --pick 555555555555****
    ```

---

### 3. `information`

Retrieves and prints detailed information (validation status, brand, issuer) for provided card numbers by looking up prefixes in external data files.

* **Syntax (CLI Arguments):**
    ```bash
    ./creditcard information --brands=<BRANDS_PATH> --issuers=<ISSUERS_PATH> <CARD_NUMBER_1> [CARD_NUMBER_2] ...
    ```
* **Syntax (Stdin):** Reads card numbers from standard input, supporting multiple cards per line.
    ```bash
    ./creditcard information --brands=<BRANDS_PATH> --issuers=<ISSUERS_PATH> --stdin
    ```
* **Arguments:**
    * `--brands=<BRANDS_PATH>`: Path to the file containing card brand prefix definitions.
    * `--issuers=<ISSUERS_PATH>`: Path to the file containing card issuer prefix definitions.
* **Output Format:** For each card, outputs the number, validation status, brand, and issuer.
* **Example:**
    ```bash
    ./creditcard information --brands=brands.txt --issuers=issuers.txt 4400430180300003
    ```

---

### 4. `issue`

Generates a **single random**, valid credit card number matching a specific brand and issuer, using the provided definition files.

* **Syntax:**
    ```bash
    ./creditcard issue --brands=<BRANDS_PATH> --issuers=<ISSUERS_PATH> --brand=<BRAND_NAME> --issuer=<ISSUER_NAME>
    ```
* **Arguments (Required):**
    * `--brands=<BRANDS_PATH>`: Path to the brand definition file.
    * `--issuers=<ISSUERS_PATH>`: Path to the issuer definition file.
    * `--brand=<BRAND_NAME>`: The desired card brand (e.g., `VISA`).
    * `--issuer=<ISSUER_NAME>`: The desired card issuer (e.g., `Kaspi Gold`).
* **Output:** Prints the newly generated, valid card number.
* **Example:**
    ```bash
    ./creditcard issue --brands=brands.txt --issuers=issuers.txt --brand=VISA --issuer=Kaspi Gold
    ```

---

## 🛑 Errors

If no command is provided, or if arguments/flags are incorrect or insufficient for the chosen command, the program will print an error message to `stderr` and exit with code `1`.