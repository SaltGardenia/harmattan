# Wards and repeated patients

Two mistakes hide well: a ward written under the wrong area, and one person registered twice. Harmattan flags both. It never rejects a record for them, and never joins two people together.

## A ward in the wrong area: NG-PLACE-004
Harmattan compares the ward name with [GRID3](https://grid3.org) v4.0 (October 2026): 9,335 ward areas across every state and all 774 local government areas, with other spellings.

It flags only when the ward is listed somewhere else, and nothing in the written area looks like it. No list holds every ward, so **an unknown ward says nothing.**

**How well it works.** We tried it on 2,762 wards published by the electoral commission, INEC, for 12 states and the FCT. It raised 2 false alarms. When we moved each ward to another area of its state, it caught 2,405 of 2,751 (87%). GRID3 also drew on INEC data, so treat this as a good sign, not proof.

It checks the addresses of patients and next of kin, by ward name.

## Perhaps the same person: NG-NAME-004
A [South African study](https://doi.org/10.23889/ijpds.v8i1.1771) of linked patient records names three common causes of duplicates: misspelling, swapped names and missing middle names.

Harmattan flags two patients when the full birth date is the same and every name matches, in any order. One record may lack one name. Two spellings match when they share a first letter and consonants, and differ by two letters at most, such as Mohammed and Muhammad.

It leaves two patients alone when:
- their national IDs, sexes or birth orders differ
- the names are Hassan and Hussaini, or Hassana and Hussaina, which are common twin names
- a name is only "Baby", "Twin" or similar, or there is one name
- the birthday is 1 January, which is often a guess, and they share no phone
- a name under five letters is spelt differently

**What it can miss:** nicknames, married names, different birth dates, and records checked at different times. Record the birth order of twins with similar names, or they may be flagged.

## The ward list
`packs/ng/wards.json.gz` comes from GRID3 under CC BY-SA 4.0. If you change and share that file, credit GRID3 and keep that licence.
