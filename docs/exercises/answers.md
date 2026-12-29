# Answers to the exercises

A test checks this table on every change.

| File | Answer | Rule |
|---|---|---|
| `1-new-baby.json` | flag | NG-NAME-001 |
| `2-id-number.json` | reject | NG-ID-001 |
| `3-twins.json` | flag | NG-PHONE-002 |
| `4-address.json` | reject | NG-PLACE-002 |
| `5-first-dose.json` | reject | NG-VAX-004 |

1. The baby is real and may need care today. Refusing the record pushes staff to invent a name such as "Baby", and that false name then stays.
2. A national ID has 11 digits. A missing ID is honest: it says "we do not know". A wrong one can point to somebody else.
3. It could join them into one child, and one twin's doses would hide the other's missing ones. Harmattan flags them for a person and never merges.
4. Aninri is in Enugu, not Kaduna. Both states' numbers are then wrong, and an outreach team may be sent to the wrong place.
5. The dose is dated before the birth. For example, a wrong birth date from memory, a day and month swapped, or a dose written on a sibling's record.
6. Compare matches records by name. A record that is not in the second run is "not in the second run", because a deleted record is not a repaired one. With the same name it says "fixed".
7. Two, then one. The server saved the first before the line dropped, so a plain repeat makes a second child. `If-None-Exist` asks "do you already have this one?". It needs a number that belongs to one patient only. A shared family phone, as used here, is not safe in real life: exercise 3 shows why. A clinic's own record number is.
8. There is no single answer. Look for a clear case, an invented record, and a source.
