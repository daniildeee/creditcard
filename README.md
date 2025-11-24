
💳 Credit Card Utility Tool
This command-line utility provides functionalities for validating, generating, and retrieving information for credit card numbers, as well as issuing new card numbers based on brand and issuer.

🚀 Usage
The program is executed using subcommands (validate, generate, information, issue).

1. validate
Validates one or more credit card numbers using the Luhn Algorithm.

Syntax:

Bash

./creditcard validate <CARD_NUMBER_1> [CARD_NUMBER_2] ...
Stdin Usage: Reads card numbers from standard input, with each line potentially containing one or more space-separated card numbers.

Bash

./creditcard validate --stdin
# Example: echo "4400430180300003 1234567890123456" | ./creditcard validate --stdin
Example:

Bash

./creditcard validate 4400430180300003 4400430180300004
2. generate
Generates valid credit card numbers based on a provided prefix/template, where * acts as a wildcard digit.

Syntax:

Bash

./creditcard generate <CARD_TEMPLATE>
Wildcard (*) Behavior: Generates all possible valid card numbers matching the template.

--pick Flag: Generates all possible cards, but outputs only one random valid card number.

Bash

./creditcard generate --pick <CARD_TEMPLATE>
Example (Generate All):

Bash

./creditcard generate 440043018030000*
Example (Pick One):

Bash

./creditcard generate --pick 555555555555****
3. information
Retrieves and prints detailed information (validation status, brand, issuer) for provided card numbers using external data files.

Syntax (CLI Arguments):

Bash

./creditcard information --brands=<BRANDS_PATH> --issuers=<ISSUERS_PATH> <CARD_NUMBER_1> [CARD_NUMBER_2] ...
Syntax (Stdin): Reads card numbers from standard input.

Bash

./creditcard information --brands=<BRANDS_PATH> --issuers=<ISSUERS_PATH> --stdin
Arguments:

--brands=<BRANDS_PATH>: Path to the file containing card brand definitions (e.g., brands.txt).

--issuers=<ISSUERS_PATH>: Path to the file containing card issuer definitions (e.g., issuers.txt).

Example:

Bash

./creditcard information --brands=brands.txt --issuers=issuers.txt 4400430180300003
4. issue
Generates a single random, valid credit card number for a specific brand and issuer, using the provided definition files.

Syntax:

Bash

./creditcard issue --brands=<BRANDS_PATH> --issuers=<ISSUERS_PATH> --brand=<BRAND_NAME> --issuer=<ISSUER_NAME>
Arguments:

--brands=<BRANDS_PATH>: Path to the brand definition file.

--issuers=<ISSUERS_PATH>: Path to the issuer definition file.

--brand=<BRAND_NAME>: The desired card brand (e.g., VISA).

--issuer=<ISSUER_NAME>: The desired card issuer (e.g., Kaspi Gold).

Example:

Bash

./creditcard issue --brands=brands.txt --issuers=issuers.txt --brand=VISA --issuer=Kaspi Gold