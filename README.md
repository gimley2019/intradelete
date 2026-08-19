# IntraDelete - MongoDB Batch Deletion Utility

Safely delete old options from the `optionsintra` collection in batches with pauses between deletions to allow MongoDB housekeeping.

## Features

- **Batch deletion**: Deletes records in batches of 1000 with 2-second pauses
- **Dry run mode**: Preview what will be deleted without actually deleting
- **Progress reporting**: Real-time progress displayed on screen and in logs
- **Logging**: All operations logged to timestamped log files
- **Safety confirmation**: Requires "yes" confirmation before deleting
- **Date-based filtering**: Delete records from a specific month/year

## Configuration

- **MongoDB**: `192.168.1.101:27017`
- **Database**: `x5db`
- **Collection**: `optionsintra`
- **Batch Size**: 1000 records per batch
- **Pause Duration**: 2 seconds between batches

## Installation

```bash
cd $HOME/go/src/intradelete
go mod tidy
go build
```

## Usage

### Dry Run (Recommended First Step)

Preview what would be deleted without actually deleting:

```bash
./intradelete --month=3 --year=2024 --dryrun
```

### Delete Records from Specific Month/Year

Delete all records from March 2024:

```bash
./intradelete --month=3 --year=2024
```

Delete all records from December 2023:

```bash
./intradelete --month=12 --year=2023
```

### Command Line Flags

- `--month` (required): Month to delete (1-12)
- `--year` (required): Year to delete (e.g., 2024)
- `--dryrun` (optional): Dry run mode - show what would be deleted without actually deleting

## Examples

```bash
# Dry run for January 2024
./intradelete --month=1 --year=2024 --dryrun

# Delete all February 2024 records
./intradelete --month=2 --year=2024

# Delete all June 2023 records
./intradelete --month=6 --year=2023
```

## Output

The utility provides:

1. **Console Output**: Real-time progress with batch numbers, counts, and percentages
2. **Log File**: Timestamped log file (e.g., `intradelete-20250120-143052.log`)

Example output:
```
2025-01-20 14:30:52.123 - Starting intradelete utility
2025-01-20 14:30:52.124 - Target: 2024-03
2025-01-20 14:30:52.124 - Dry run: false
2025-01-20 14:30:52.125 - Connected to MongoDB successfully
2025-01-20 14:30:52.234 - Found 45678 documents to delete
2025-01-20 14:30:55.456 - Batch 1: Deleted 1000 documents (Total: 1000/45678, 2.2%)
2025-01-20 14:30:58.789 - Batch 2: Deleted 1000 documents (Total: 2000/45678, 4.4%)
...
```

## Safety Features

1. **Confirmation Prompt**: Requires typing "yes" before deletion starts
2. **Dry Run Mode**: Test first without deleting anything
3. **Batch Processing**: Deletes in small batches to reduce MongoDB load
4. **Pause Between Batches**: Allows MongoDB to perform housekeeping
5. **Comprehensive Logging**: Full audit trail of all operations

## Log Files

Log files are created in the current directory with naming format:
```
intradelete-YYYYMMDD-HHMMSS.log
```

Each log contains:
- Start time and parameters
- Connection status
- Total document count
- Batch-by-batch progress
- Completion summary

## Running in Background

To run in the background and redirect output:

```bash
nohup ./intradelete --month=3 --year=2024 > intradelete.out 2>&1 &
```

Check progress:
```bash
tail -f intradelete.out
# Or check the log file
tail -f intradelete-*.log
```

## MongoDB Query

The utility uses this filter to find records:

```javascript
{
  systemtime: {
    $gte: ISODate("2024-03-01T00:00:00Z"),
    $lt: ISODate("2024-04-01T00:00:00Z")
  }
}
```

## Troubleshooting

### "Failed to connect to MongoDB"
- Check that MongoDB is running on 192.168.1.101:27017
- Verify network connectivity: `ping 192.168.1.101`
- Test MongoDB connection: `mongosh mongodb://192.168.1.101:27017`

### "No documents found"
- Verify the month/year has data:
  ```bash
  mongosh mongodb://192.168.1.101:27017/x5db
  db.optionsintra.countDocuments({
    systemtime: {
      $gte: ISODate("2024-03-01"),
      $lt: ISODate("2024-04-01")
    }
  })
  ```

### Slow deletion
- This is expected for large datasets
- The pauses between batches are intentional
- Monitor MongoDB performance during deletion

## Performance Considerations

- Batch size of 1000 balances speed and resource usage
- 2-second pauses prevent overwhelming MongoDB
- For very large deletions, consider running overnight
- Monitor MongoDB logs during operation

## Notes

- Only deletes records from the **specified month/year** (not before/after)
- Uses UTC timezone for date comparisons
- Requires explicit "yes" confirmation (typing "y" or anything else cancels)
- Creates a new log file for each run
