###  1. Modular Approach

I structured the code into logical packages:

- **`main`** handles argument parsing and overall orchestration  
- **`processor`** includes the business logic for reading records, tracking events and attributes, and generating output  
- **`utils`** contains common helpers like signal handling and output validation  
- **`stream`** was reused to efficiently parse the input file line-by-line  

---

###  2. Streaming & Efficiency

To handle large input files, application using streaming approach 
This avoids loading the entire file into memory and processes each record as it's read.

---

### 3. Deduplication Logic

To avoid counting duplicate records, I kept a global `visitedIDs` map keyed by the record ID.  
This ensures that each event or attribute update is only processed once.

---

### 4. Event Aggregation

Instead of storing every event ID, I used a `map[string]int` per user to count event types.  
This avoids nested maps and improves performance, especially with large numbers of duplicate events.

---

### 5. Attribute Update Handling

For attributes, I store the latest value per key based on timestamp.  
If a new record comes in with a newer or equal timestamp, it replaces the previous value.

---

### 6. CSV Output Generation

The output is written using a buffered writer for efficiency.  
I sort the user IDs numerically (where possible), and sort attributes and event keys alphabetically to ensure consistent output formatting.



## How to Run

```bash
go run main/main.go -input <input_file> -output <output_file> -verify data/verify.1.csv
```

---

## Example

```bash
 go run main/main.go -in data/messages.1.data -out data/output1.csv -verify data/verify.1.csv
```

I also tested on different datasets to evaluate all the scenarios.
