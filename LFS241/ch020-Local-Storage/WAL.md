understanding **WAL** and **ACID** is perfect. These concepts explain how Prometheus ensures your data isn't lost if your server crashes or loses power.

---

### 1. What is ACID?
Before explaining the log, you must understand the "Golden Rules" of databases. **ACID** is an acronym for four properties that guarantee a database transaction is processed reliably:

*   **A - Atomicity**: "All or Nothing." If you transfer $100 from Bank Account A to B, both the "subtract" and "add" must happen. If the power goes out halfway, neither should happen.
*   **C - Consistency**: The database must follow its own rules. You can't have a "count" that is a negative number if your schema forbids it.
*   **I - Isolation**: If two people edit the same data at the exact same time, the database handles them one-by-one so they don't corrupt each other.
*   **D - Durability**: Once the database says "Success," the data must be safe, even if the building loses power one second later.

---

### 2. How WAL (Write-Ahead Logging) works
Prometheus (and PostgreSQL, SQLite, etc.) uses **WAL** to achieve **Durability**. 

Writing data to a main database file is "expensive" and "slow" because the computer has to find specific spots on the disk to change. If the computer crashes while doing this, the main file might get corrupted.

**The WAL Process:**
1.  **Incoming Metric**: A new sample arrives (e.g., `cpu_usage: 50`).
2.  **The Log First**: Instead of updating the giant database blocks immediately, Prometheus appends this record to a simple text-like file called the **WAL**. (This is very fast because it's just "adding to the end of a list").
3.  **Acknowledge**: Once the tiny WAL file is safe on disk, Prometheus tells you "Success." (This satisfies the **D** in ACID).
4.  **Checkpointing**: Every few hours, Prometheus takes the pile of notes in the WAL and "merges" them into the main database blocks (the `.mmap` files). It then deletes the old WAL.

---

### 3. What happens during a Crash?
Imagine the power cuts **after** step 2 but **before** step 4.
*   **The Main Database**: Does NOT have your new metric yet.
*   **The WAL**: DOES have your metric.
*   **On Restart**: Prometheus looks at the WAL and says: *"Hey, I see some metrics here that haven't been moved to the main database yet. Let me 'replay' them."*

**Result**: You lost 0 data. 

### Why this matters for Chapter 20 (Performance):
In Prometheus, the WAL lives in your storage directory (usually `/prometheus/wal`). 
*   If your disk is **too slow**, the "Write-Ahead" part becomes a bottleneck.
*   If your **memory (RAM) is full**, Prometheus can't keep the WAL in its "preview" cache, and performance drops.
