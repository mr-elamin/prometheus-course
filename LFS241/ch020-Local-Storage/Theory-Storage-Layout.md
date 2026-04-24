# Chapter 20: Prometheus Local Storage (TSDB)

## 1. The Core Objective
Prometheus uses a custom-built **Time Series Database (TSDB)**. It is optimized for:
*   **High-speed Ingestion**: Millions of samples appearing every second.
*   **Sequential Reads**: "Give me the last 1 hour of CPU data for this specific server."

---

## 2. The Lifecycle of a Block
When a sample is scraped, it follows a specific path to move from "Live" to "History."

### The Sequence:
1.  **Incoming**: Data goes to **RAM** (for queries) and **WAL** (for safety) simultaneously.
2.  **After ~120 samples**: Data is moved from RAM to **`chunks_head`** (still part of the "Active Window"). This keeps RAM usage low.
3.  **After 2 Hours**: Prometheus takes the `chunks_head` and the current labels and writes a **New Block** folder (e.g., `01KPV...`).
4.  **Cleanup**: The old WAL files and `chunks_head` files for that 2-hour window are **deleted** because the permanent Block is now safe.

### Component State Summary:
| Component | Time State | Location | Mutable? | Purpose |
| :--- | :--- | :--- | :--- | :--- |
| **Head Block (RAM)**| Newest (< 2h) | RAM | Yes | Fastest possible access (Volatile). |
| **`/wal/`** | Newest (< 2h) | Disk | Yes (Append) | Crash Recovery "Insurance" (Never queried). |
| **`/chunks_head/`** | Active (2h - Now) | Disk | Yes | RAM offloading while in the "active" window. |
| **`/01K.../` (Block)**| Old (2h - 36h) | Disk | **NO** | Mid-size blocks (6h, 18h). Merged for efficiency. |
| **Max Block** | Final (36h / 1.5d)| Disk | **NO** | The "10% limit". Final state before deletion. |

---

## 3. The Block Directory Layout
Once data is 2 hours old, it is "frozen" into a folder named with a **ULID** (e.g., `01CKX4...`).

| File | Role | Analogy |
| :--- | :--- | :--- |
| **`meta.json`** | Metadata | The **Label** on a storage box (Tells you what's inside). |
| **`chunks/`** | Raw Data | The **Contents** of the box (The actual numbers). |
| **`index`** | Search Map | The **Index** at the back of a book (Tells you which page to look at). |
| **`tombstones`**| Delete Notes | A **Post-it** record of "Hidden" data. Details below. |

---

## 4. Tombstones: The "Soft Delete" Mechanism
Prometheus blocks are **Immutable** (they cannot be changed once written). So, what happens when you run a delete command or when data expires?

### How it works:
1.  **Marking for Death**: When you delete a series via the API, Prometheus doesn't scan the 10GB `chunks/` files and erase bytes. Instead, it writes a record in the `tombstones` file.
2.  **The "Filter" Layer**: When a query arrives, Prometheus:
    *   Reads the `index` (finds the data).
    *   Checks the `tombstones` file.
    *   If the data is in the `tombstones`, it **filters it out** of the results.
    *   *Result*: To the user, the data looks gone, but on disk, it is still taking up space.

### When does data actually disappear?
The physical deletion happens during **Compaction** (The Snowball):
1.  **Level Up**: When three 2-hour blocks are merged into one 6-hour block.
2.  **The Purge**: During the merge, Prometheus reads the `tombstones` from the source blocks. It simply **refuses to write** those specific samples into the new, larger block.
3.  **New Start**: The new compacted block gets a **fresh, empty `tombstones` file** (unless you issued a new delete command during the compaction process).
4.  **Cleanup**: Once the new block is safe, the old folders (containing the old data and the old tombstones) are deleted entirely.

---

## 5. Compaction: The "Snowball" Effect
Prometheus doesn't like having hundreds of small 2-hour folders. It merges them to save space and speed up queries.

**The Leveling System:**
*   **Level 0**: Individual 2-hour blocks.
*   **Level 1**: Three 2h blocks $\rightarrow$ One **6h** block.
*   **Level 2**: Three 6h blocks $\rightarrow$ One **18h** block.
*   **Level 3**: ...and so on.

**Why Compact?**
1.  **Lower Query Overhead**: Every block has its own `index`. A 24-hour query would have to consult 12 different index files. Compaction merges these into one, making the "search" much faster.
2.  **Series De-duplication**: If a series (e.g., `up{job="node"}`) exists in all 12 blocks, its identity is stored 12 times. Compaction merges these into a single entry in the new index.

**The "10% Rule":**
Compaction stops when a block reaches **10% of your retention time**. 
*   If retention is **15 days**, max block size is **1.5 days** (36 hours).
*   This allows Prometheus to delete old data by simply deleting one 1.5-day folder at a time.

---

## 5. How a Query Works (The Search Path)
When you send a query like `rate(http_requests_total{job="api"}[5m])`, Prometheus does the following:

1.  **Consult `meta.json`**: It looks at all block folders and checks the `minTime` and `maxTime`. If your query is for "Yesterday at 2 PM," it ignores any block that doesn't cover that time range.
2.  **The Index Lookup**: Inside the relevant blocks, it opens the `index` file.
    *   It looks for the label `job="api"`.
    *   The index returns a set of **Postings** (pointers). 
    *   Example: "The data for `http_requests_total{job="api"}` is in `chunks/000001` starting at byte offset `1024` and ending at `2048`."
3.  **Binary Retrieval**: Prometheus jumps directly to that binary address in the chunk file, pulls the raw samples, and returns the vector to you.

---

## 6. Metadata Deep Dive
Every block has a `meta.json`. Here is what it looks like and what the fields mean:

```json
{
    "ulid": "01KPQV4WSHZWW2E75CR2QDNY18",
    "minTime": 1776692361653,           // Data starts at this timestamp
    "maxTime": 1776751200000,           // Data ends at this timestamp
    "stats": {
        "numSamples": 17961280,         // Total data points
        "numSeries": 12142              // Unique metric combinations
    },
    "compaction": {
        "level": 3,                     // How many times it has been merged. 
                                        // Level 1 (3 x 2h blocks = 6h)
                                        // Level 2 (3 x 6h blocks = 18h)
                                        // Level 3 (2 x 18h blocks = 36h / 1.5 days)
        "sources": [                    // The original 2-hour blocks that lived here
            "01KPP3... ", 
            "01KPP4... "
        ]
    }
}
```

---

## 6. Important Operational Flags (The "Tunables")
Prometheus TSDB is mostly self-managing, but you can control it with these CLI flags. 

**CRITICAL NOTE**: These settings **CANNOT** be set in the `prometheus.yml` config file. They must be passed as arguments when starting the binary (or via Environment Variables in some Docker entrypoints).
**Priority**: CLI Arguments always take priority over defaults.

| Flag | Purpose | Default |
| :--- | :--- | :--- |
| `--storage.tsdb.path` | Where data lives on disk. | `data/` |
| `--storage.tsdb.retention.time`| How long to keep samples. | `15d` |
| `--storage.tsdb.retention.size`| Max total disk used (e.g., `50GB`). | unset |
| `--storage.tsdb.no-lockfile` | Disables the `lock` file. | false |
| `--storage.tsdb.wal-compression`| Compresses WAL files to save space. | false |

### Clarifications on Flags:
*   **`retention.size`**: This is for the **TOTAL** size of the `/prometheus` directory, not the size of a single chunk file. If your disk is 100GB, you might set this to `80GB` to prevent the disk from filling up completely.
*   **`no-lockfile`**: Used for older filesystems or specific Network File Systems (NFS) that don't support the `flock()` syscall in the OS kernel. Disabling this is **dangerous** if two processes touch the folder.

---

## 7. Manual Maintenance: "Written-Out Blocks"
When a block folder (like `01KP2KC3FFY...`) is written to disk, it is called a **Written-out Block**.

### Why is this important?
1.  **Self-Contained**: Each folder has its own `index`, `meta.json`, and `chunks`. It does **not** rely on other blocks.
2.  **Safe Deletion**: If a specific block becomes corrupted (e.g., a disk error on one specific sector), you can delete that **entire folder** while Prometheus is stopped. 
    *   **Result**: You only lose the data for those specific 2 hours; the rest of your history remains intact.
3.  **ULID Integrity**: These are the "normal" blocks you see. The term "written-out" just means they are no longer in RAM/WAL and are now permanent files.

### Anatomy of your `ls -R` output:
Looking at your terminal output for block `01KP2KC3FFY...`:
*   **`index` (38.2M)**: A large search map for the labels in this block.
*   **`chunks/000001` (368.7M)**: This is the raw binary data. 
    *   *Is there a limit?* Yes, Prometheus usually caps individual chunk files at **512MB**. If a 2-hour window has more data, you will see `000002`, `000003`, etc., inside that same `chunks/` folder.

---

## 8. Critical Limitations (PCA Exam Question Tip)
1.  **No Clustering**: Local storage is **Local**. If the disk dies, the data dies.
2.  **Single Node**: You cannot "replicate" the local database to another server automatically.
3.  **Scale**: You are limited by the size of the biggest disk you can attach to one machine.

**Solution**: For better durability, use **Remote Write** (Chapter 19) or **Thanos**.
