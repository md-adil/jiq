# jiq - JavaScript Inline Query

A command-line tool that allows you to use JavaScript expressions to query and transform data from various sources.

Built in Go with a JavaScript runtime for maximum performance and portability.

## Installation

### From Source

```bash
git clone https://github.com/md-adil/jiq.git
cd jiq
make build
```

### Binary Releases

Download pre-built binaries from the [releases page](https://github.com/md-adil/jiq/releases).

## Usage

```bash
jiq [filename] [query]

# Examples
jiq data.json '$'                              # Output entire file
jiq data.json '$.map(x => x.name)'            # Extract names using JavaScript
jiq data.json '$.filter(x => x.age > 25)'     # Filter using JavaScript
jiq data.json '$[0].address.city'             # Access nested properties

# Pipe data
cat data.json | jiq '$.length'                # Get array length
curl -s api.com/data | jiq '$.results'        # Query API results

# Different output formats
jiq data.json '$' --print table               # Table format
jiq data.json '$' --save output.yaml          # Save as YAML
```

## Architecture

### Directory Structure

```
jiq/
├── go/                          # Go source code
│   ├── cmd/
│   │   └── jiq/                 # Main application entry point
│   ├── internal/                # Internal packages (not exported)
│   │   ├── evaluator/           # JavaScript evaluation engine
│   │   ├── parser/              # Data format parsers
│   │   ├── printer/             # Output formatters
│   │   └── processor/           # Main processing logic
│   ├── pkg/                     # Public packages
│   │   └── file/                # File system operations
│   └── js/                      # JavaScript modules and utilities
│       ├── utils.js             # General utility functions
│       ├── jq-compat.js        # jq compatibility layer
│       └── README.md           # JavaScript modules documentation
├── go.mod                       # Go module definition
├── Makefile                     # Build automation
└── README.md                    # This file
```

### Features

- **Full JavaScript Runtime**: Powered by [goja](https://github.com/dop251/goja) for complete ECMAScript support
- **Multiple Input Formats**: JSON, YAML, CSV, XML, HTML, plain text, .env files, directory listings
- **Flexible Output**: JSON, table format, save to various file formats
- **Built-in Utilities**: Extensive JavaScript utility library and jq compatibility layer
- **High Performance**: Native Go binary with embedded JavaScript engine

## Examples

# Let's start


    jiq

output

    ┌──────────────┬───────────┬──────┐
    │ base         │ type      │ size │
    ├──────────────┼───────────┼──────┤
    │ .git         │ directory │ --   │
    │ .vscode      │ directory │ --   │
    │ assets       │ directory │ --   │
    │ build        │ directory │ --   │
    │ docs         │ directory │ --   │
    │ node_modules │ directory │ --   │
    │ src          │ directory │ --   │
    │ stubs        │ directory │ --   │
    └──────────────┴───────────┴──────┘

filter directory only

    jiq . '.filter(x => x.isDirectory)'

output

    ┌──────────────┬───────────┬──────┐
    │ base         │ type      │ size │
    ├──────────────┼───────────┼──────┤
    │ .git         │ directory │ --   │
    │ .vscode      │ directory │ --   │
    │ assets       │ directory │ --   │
    │ build        │ directory │ --   │
    │ docs         │ directory │ --   │
    │ node_modules │ directory │ --   │
    │ src          │ directory │ --   │
    │ stubs        │ directory │ --   │
    └──────────────┴───────────┴──────┘

rename js to ts file

    jiq . '.filter(x => x.ext === "js").each(x => x.rename(x.name + ".ts"))'


output
    
    rename all js files to ts on specified directory

goto [File](?id=file) section

let say we have a `package.json` file

    jiq package.json .scripts

```json
{
    "start": "node index.js"
}
```

see [JSON](modules?id=json)

get json from url and print as table.

    jiq https://reqres.in/api/users '.data' --print table

output

    ┌─────────┬────┬────────────────────────────┬────────────┬───────────┬───────────────────────────────────────────────────────────────────────┐
    │ (index) │ id │           email            │ first_name │ last_name │                                avatar                                 │
    ├─────────┼────┼────────────────────────────┼────────────┼───────────┼───────────────────────────────────────────────────────────────────────┤
    │    0    │ 1  │  'george.bluth@reqres.in'  │  'George'  │  'Bluth'  │  'https://s3.amazonaws.com/uifaces/faces/twitter/calebogden/128.jpg'  │
    │    1    │ 2  │  'janet.weaver@reqres.in'  │  'Janet'   │ 'Weaver'  │ 'https://s3.amazonaws.com/uifaces/faces/twitter/josephstein/128.jpg'  │
    │    2    │ 3  │   'emma.wong@reqres.in'    │   'Emma'   │  'Wong'   │ 'https://s3.amazonaws.com/uifaces/faces/twitter/olegpogodaev/128.jpg' │
    │    3    │ 4  │    'eve.holt@reqres.in'    │   'Eve'    │  'Holt'   │ 'https://s3.amazonaws.com/uifaces/faces/twitter/marcoramires/128.jpg' │
    │    4    │ 5  │ 'charles.morris@reqres.in' │ 'Charles'  │ 'Morris'  │ 'https://s3.amazonaws.com/uifaces/faces/twitter/stephenmoon/128.jpg'  │
    │    5    │ 6  │  'tracey.ramos@reqres.in'  │  'Tracey'  │  'Ramos'  │  'https://s3.amazonaws.com/uifaces/faces/twitter/bigmancho/128.jpg'   │
    └─────────┴────┴────────────────────────────┴────────────┴───────────┴───────────────────────────────────────────────────────────────────────┘

see [printer](output?id=print)

with json output

    jiq https://reqres.in/api/users '.data.head(3).pick({email: "email", name: (x) => x.first_name + " " + x.last_name })'

see all available array functions [array](?id=array), and [JSON](?id=json)

output

    [
        { email: 'george.bluth@reqres.in', name: 'George Bluth' },
        { email: 'janet.weaver@reqres.in', name: 'Janet Weaver' },
        { email: 'emma.wong@reqres.in', name: 'Emma Wong' }
    ]

Read full [documentation](https://md-adil.github.io/jiq/) here.
