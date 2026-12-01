# keptang design prototype

Run python3 -m http.server 4173 --bind 127.0.0.1 from this directory, then open http://127.0.0.1:4173.

This standalone, zero-dependency prototype uses sample data held in page memory. It supports selecting several slips from the gallery, reviewing each draft, and validating then saving the full batch atomically in the local demo state. Camera capture remains one slip per capture. Files are previewed with temporary object URLs and never uploaded or persisted; the prototype does not perform OCR or sync financial providers.

An optional category memory can be created or edited directly in Settings for any counterparty name, income/expense type, and existing category, or learned after a confirmed transaction. Only these rules persist in this browser's local storage; transactions and financial values reset with the page and are never written to storage. Rules do not sync with LINE or other devices, and can be reviewed, edited, or deleted in Settings. LIFF compatibility is a target; Android and iOS device behavior has not been tested.
