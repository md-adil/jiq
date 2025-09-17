# JavaScript Modules for jiq

This directory contains JavaScript modules that provide utility functions for jiq evaluations.

## Files

### utils.js
General utility functions for common operations:
- **Array utilities**: `head()`, `tail()`, `first()`, `last()`, `unique()`, `flatten()`, `chunk()`
- **Object utilities**: `pick()`, `omit()`, `groupBy()`, `sortBy()`
- **String utilities**: `titleCase()`, `camelCase()`, `kebabCase()`, `snakeCase()`
- **Math utilities**: `sum()`, `avg()`, `min()`, `max()`
- **Date utilities**: `formatDate()`, `parseDate()`

### jq-compat.js
jq compatibility layer that provides jq-like functions:
- **Core functions**: `map()`, `select()`, `filter()`, `keys()`, `values()`, `length()`
- **Array functions**: `reverse()`, `sort()`, `sort_by()`, `group_by()`, `unique()`, `flatten()`
- **String functions**: `split()`, `join()`, `startswith()`, `endswith()`, `ltrimstr()`, `rtrimstr()`
- **Type functions**: `type()`, `tostring()`, `tonumber()`, `has()`, `contains()`

## Usage

These modules are automatically loaded into the JavaScript runtime when executing queries. You can use any of these functions directly in your jiq expressions:

```bash
# Using utility functions
jiq data.json '$.map(x => pick(x, ["name", "age"]))'
jiq data.json '$.filter(x => x.age > avg($.map(y => y.age)))'

# Using jq-compatible functions
jiq data.json 'map(select(.age > 25))'
jiq data.json 'group_by(.department)'
jiq data.json 'sort_by(.name)'
```

## Extending

To add new utility functions:

1. Add the function to the appropriate file (`utils.js` for general utilities, `jq-compat.js` for jq compatibility)
2. Export the function in the module.exports object
3. Update the Go evaluator to load the new functions if needed

## Function Reference

### Array Operations
- `head(arr, n)` - Get first n elements
- `tail(arr, n)` - Get last n elements
- `first(arr)` - Get first element
- `last(arr)` - Get last element
- `unique(arr)` - Remove duplicates
- `flatten(arr, depth)` - Flatten nested arrays
- `chunk(arr, size)` - Split array into chunks

### Object Operations
- `pick(obj, keys)` - Select specific keys
- `omit(obj, keys)` - Exclude specific keys
- `groupBy(arr, keyFn)` - Group by key/function
- `sortBy(arr, keyFn)` - Sort by key/function

### String Operations
- `split(str, sep)` - Split string
- `join(arr, sep)` - Join array elements
- `startswith(str, prefix)` - Check if starts with
- `endswith(str, suffix)` - Check if ends with
- Case conversion: `titleCase()`, `camelCase()`, `kebabCase()`, `snakeCase()`

### Math Operations
- `sum(arr)` - Sum of numbers
- `avg(arr)` - Average of numbers
- `min(arr)` - Minimum value
- `max(arr)` - Maximum value

### Type Operations
- `type(obj)` - Get type name
- `length(obj)` - Get length/size
- `keys(obj)` - Get object keys
- `values(obj)` - Get object values
- `has(obj, key)` - Check if key exists
- `contains(arr, val)` - Check if array contains value