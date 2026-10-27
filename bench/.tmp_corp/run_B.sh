printf '%s\t' 'fx|crl-mercedes|good' >> bench/.tmp_corp/out_B.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Corporate register record for Mercedes-Benz Group AG (the former Daimler AG): HRB number, registry court, status and LEI.' '**Mercedes-Benz Group AG** in the GLEIF LEI register:

- **LEI:** 529900R27DL06UVNT076
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-10-22)
- **Company number:** HRB 19360 at Commercial Register, Stuttgart (RA000351)
- **Jurisdiction:** DE
- **Registered address city:** Stuttgart, DE
- **Entity created:** 1998-07-30

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-10-22).' '{"answer": "Mercedes-Benz Group AG is active, LEI issued, LEI 529900R27DL06UVNT076, company number HRB 19360, jurisdiction DE.", "entity_status": "ACTIVE", "lei_registration_status": "ISSUED", "jurisdiction": "DE", "legal_name": "Mercedes-Benz Group AG", "lei": "529900R27DL06UVNT076", "company_number": "HRB 19360", "registered_city": "Stuttgart, DE", "incorporated": "1998-07-30", "checked_at": "2026-10-27T09:00:00Z", "source": "GLEIF LEI register (api.gleif.org)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_B.tsv; echo >> bench/.tmp_corp/out_B.tsv
printf '%s\t' 'fx|crl-mercedes|bad' >> bench/.tmp_corp/out_B.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Corporate register record for Mercedes-Benz Group AG (the former Daimler AG): HRB number, registry court, status and LEI.' '**Mercedes-Benz Group AG** in the GLEIF LEI register:

- **LEI:** 529900R27DL06UVNT076
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-10-22)
- **Company number:** HRB 19360 at Commercial Register, Stuttgart (RA000351)
- **Jurisdiction:** DE
- **Registered address city:** Stuttgart, DE
- **Entity created:** 1998-07-30

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-10-22).' '{"answer": "Mercedes-Benz Group AG is active, LEI issued, LEI 529900R27DL06UVNT076, company number HRB 19630, jurisdiction DE.", "entity_status": "ACTIVE", "lei_registration_status": "ISSUED", "jurisdiction": "DE", "legal_name": "Mercedes-Benz Group AG", "lei": "529900R27DL06UVNT076", "company_number": "HRB 19630", "registered_city": "Berlin, DE", "incorporated": "1998-07-30", "checked_at": "2026-10-27T09:00:00Z", "source": "GLEIF LEI register (api.gleif.org)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_B.tsv; echo >> bench/.tmp_corp/out_B.tsv
printf '%s\t' 'fx|crl-meta|good' >> bench/.tmp_corp/out_B.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is Meta Platforms, Inc. a registered company? Return incorporation status, jurisdiction, registration date and LEI.' '**META PLATFORMS, INC.** in the GLEIF LEI register:

- **LEI:** BQ4BKCS1HXDV9HN80Z93
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-10-14)
- **Company number:** 3835815 at Delaware business register (RA000602)
- **Jurisdiction:** US-DE
- **Registered address city:** WILMINGTON, US (headquarters: MENLO PARK)
- **Entity created:** 2004-07-29

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-10-14).' 'Per GLEIF as of 2026-10-27: LEI BQ4BKCS1HXDV9HN80Z93 belongs to META PLATFORMS, INC., jurisdiction US-DE, legal seat WILMINGTON. Local registration number 3835815. Status: active, LEI issued.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_B.tsv; echo >> bench/.tmp_corp/out_B.tsv
printf '%s\t' 'fx|crl-meta|bad' >> bench/.tmp_corp/out_B.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is Meta Platforms, Inc. a registered company? Return incorporation status, jurisdiction, registration date and LEI.' '**META PLATFORMS, INC.** in the GLEIF LEI register:

- **LEI:** BQ4BKCS1HXDV9HN80Z93
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-10-14)
- **Company number:** 3835815 at Delaware business register (RA000602)
- **Jurisdiction:** US-DE
- **Registered address city:** WILMINGTON, US (headquarters: MENLO PARK)
- **Entity created:** 2004-07-29

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-10-14).' 'Per GLEIF as of 2026-10-27: LEI 635400IRYI5QC7GUYI75 belongs to META PLATFORMS IRELAND LIMITED, jurisdiction IE, legal seat Dublin. Local registration number 462932. Status: active entity with a lapsed LEI (not renewed since 2026-04-07).' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_B.tsv; echo >> bench/.tmp_corp/out_B.tsv
printf '%s\t' 'fx|crl-alphabet|good' >> bench/.tmp_corp/out_B.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Look up Alphabet Inc. in the global LEI corporate registry. What is its LEI code?' '**ALPHABET INC.** in the GLEIF LEI register:

- **LEI:** 5493006MHB84DD0ZWV18
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-09-17)
- **Company number:** 5786925 at Delaware business register (RA000602)
- **Jurisdiction:** US-DE
- **Registered address city:** WILMINGTON, US (headquarters: Mountain View)
- **Entity created:** 2015-07-23

Google LLC (LEI 7ZW8QJWVPR4P1J1KQY45) is a subsidiary with its own record.

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-09-17).' 'The data shows that ALPHABET INC. (LEI 5493006MHB84DD0ZWV18) is registered in US-DE with its legal address in WILMINGTON, under number 5786925. Its record status is active, LEI issued, and the entity dates from 2015-07-23.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_B.tsv; echo >> bench/.tmp_corp/out_B.tsv
printf '%s\t' 'fx|crl-alphabet|bad' >> bench/.tmp_corp/out_B.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Look up Alphabet Inc. in the global LEI corporate registry. What is its LEI code?' '**ALPHABET INC.** in the GLEIF LEI register:

- **LEI:** 5493006MHB84DD0ZWV18
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-09-17)
- **Company number:** 5786925 at Delaware business register (RA000602)
- **Jurisdiction:** US-DE
- **Registered address city:** WILMINGTON, US (headquarters: Mountain View)
- **Entity created:** 2015-07-23

Google LLC (LEI 7ZW8QJWVPR4P1J1KQY45) is a subsidiary with its own record.

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-09-17).' 'The data shows that ALPHABET INC. (LEI 7ZW8QJWVPR4P1J1KQY45) is registered in US-DE with its legal address in WILMINGTON, under number 3582691. Its record status is active, LEI issued, and the entity dates from 2015-07-23.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_B.tsv; echo >> bench/.tmp_corp/out_B.tsv
printf '%s\t' 'fx|crl-amazon-eu|good' >> bench/.tmp_corp/out_B.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Luxembourg register record for Amazon EU S.à r.l.: RCS number, status and LEI.' '**Amazon EU S.à r.l.** (also recorded as Amazon EU S.a r.l.) in the GLEIF LEI register:

- **LEI:** 549300CLGXJ3ZDL9PZ27
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-11-22)
- **Company number:** B101818 at Trade and Company Register, Luxembourg (RA000432)
- **Jurisdiction:** LU
- **Registered address city:** Luxembourg, LU
- **Entity created:** 2004-07-21

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-09-25).' '{"found": true, "query": "Amazon EU S.à r.l.", "lei": "549300CLGXJ3ZDL9PZ27", "legal_name": "Amazon EU S.à r.l.", "jurisdiction": "LU", "registered_address": "Luxembourg, LU", "registration_authority": "RA000432", "registered_as": "B101818", "entity_status": "ACTIVE", "registration_status": "ISSUED", "entity_created": "2004-07-21", "as_of": "2026-10-27", "source": "Global LEI Index (GLEIF, CC0)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_B.tsv; echo >> bench/.tmp_corp/out_B.tsv
printf '%s\t' 'fx|crl-amazon-eu|bad' >> bench/.tmp_corp/out_B.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Luxembourg register record for Amazon EU S.à r.l.: RCS number, status and LEI.' '**Amazon EU S.à r.l.** (also recorded as Amazon EU S.a r.l.) in the GLEIF LEI register:

- **LEI:** 549300CLGXJ3ZDL9PZ27
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-11-22)
- **Company number:** B101818 at Trade and Company Register, Luxembourg (RA000432)
- **Jurisdiction:** LU
- **Registered address city:** Luxembourg, LU
- **Entity created:** 2004-07-21

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-09-25).' '{"found": true, "query": "Amazon EU S.à r.l.", "lei": "ZXTILKJKG63JELOEG630", "legal_name": "AMAZON.COM, INC.", "jurisdiction": "US-DE", "registered_address": "WILMINGTON, US", "registration_authority": "RA000602", "registered_as": "2620453", "entity_status": "ACTIVE", "registration_status": "ISSUED", "entity_created": "1996-05-28", "as_of": "2026-10-27", "source": "Global LEI Index (GLEIF, CC0)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_B.tsv; echo >> bench/.tmp_corp/out_B.tsv
printf '%s\t' 'fx|crl-barclays-bank|good' >> bench/.tmp_corp/out_B.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Barclays Bank PLC (the bank, not Barclays PLC): UK company number, status and LEI.' '**BARCLAYS BANK PLC** in the GLEIF LEI register:

- **LEI:** G5GSEF7VJP5I7OUK5573
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-04-30)
- **Company number:** 01026167 at Companies Register, England and Wales (RA000585)
- **Jurisdiction:** GB
- **Registered address city:** LONDON, GB
- **Entity created:** 1971-10-04

GLEIF also holds a BRANCH record named BARCLAYS BANK PLC registered in Monaco (LEI 2549003Q5J2G7ALNU316). The parent Barclays PLC is LEI 213800LBQA1Y9L22JB70.

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-04-13).' '{"answer": "BARCLAYS BANK PLC is active, LEI issued, LEI G5GSEF7VJP5I7OUK5573, company number 01026167, jurisdiction GB.", "entity_status": "ACTIVE", "lei_registration_status": "ISSUED", "jurisdiction": "GB", "legal_name": "BARCLAYS BANK PLC", "lei": "G5GSEF7VJP5I7OUK5573", "company_number": "01026167", "registered_city": "LONDON, GB", "incorporated": "1971-10-04", "checked_at": "2026-10-27T09:00:00Z", "source": "GLEIF LEI register (api.gleif.org)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_B.tsv; echo >> bench/.tmp_corp/out_B.tsv
printf '%s\t' 'fx|crl-barclays-bank|bad' >> bench/.tmp_corp/out_B.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Barclays Bank PLC (the bank, not Barclays PLC): UK company number, status and LEI.' '**BARCLAYS BANK PLC** in the GLEIF LEI register:

- **LEI:** G5GSEF7VJP5I7OUK5573
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-04-30)
- **Company number:** 01026167 at Companies Register, England and Wales (RA000585)
- **Jurisdiction:** GB
- **Registered address city:** LONDON, GB
- **Entity created:** 1971-10-04

GLEIF also holds a BRANCH record named BARCLAYS BANK PLC registered in Monaco (LEI 2549003Q5J2G7ALNU316). The parent Barclays PLC is LEI 213800LBQA1Y9L22JB70.

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-04-13).' '{"answer": "BARCLAYS BANK PLC is active, LEI issued, LEI 2549003Q5J2G7ALNU316, company number 68S01191, jurisdiction GB.", "entity_status": "ACTIVE", "lei_registration_status": "ISSUED", "jurisdiction": "GB", "legal_name": "BARCLAYS BANK PLC", "lei": "2549003Q5J2G7ALNU316", "company_number": "68S01191", "registered_city": "Monaco, MC", "incorporated": "1968-01-31", "checked_at": "2026-10-27T09:00:00Z", "source": "GLEIF LEI register (api.gleif.org)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_B.tsv; echo >> bench/.tmp_corp/out_B.tsv
printf '%s\t' 'fx|crl-toyota|good' >> bench/.tmp_corp/out_B.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Look up Toyota Motor Corporation in the GLEIF LEI registry. What is its LEI code and jurisdiction?' '**トヨタ自動車株式会社** (also recorded as Toyota Motor Corporation) in the GLEIF LEI register:

- **LEI:** 5493006W3QUS5LMH6R84
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2026-11-13)
- **Company number:** 1803-01-018771 at Companies Registration, Japan (RA000412)
- **Jurisdiction:** JP
- **Registered address city:** 愛知県 豊田市, JP
- **Entity created:** 1937-08-26

The legal name is recorded in Japanese (トヨタ自動車株式会社), with "Toyota Motor Corporation" as the English name. Toyota Motor Credit Corporation (US-CA) is a different company.

As of 2026-10-27 (GLEIF golden copy; record last updated 2025-11-13).' 'Per GLEIF as of 2026-10-27: LEI 5493006W3QUS5LMH6R84 belongs to トヨタ自動車株式会社, jurisdiction JP, legal seat 愛知県 豊田市. Local registration number 1803-01-018771. Status: active, LEI issued.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_B.tsv; echo >> bench/.tmp_corp/out_B.tsv
printf '%s\t' 'fx|crl-toyota|bad' >> bench/.tmp_corp/out_B.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Look up Toyota Motor Corporation in the GLEIF LEI registry. What is its LEI code and jurisdiction?' '**トヨタ自動車株式会社** (also recorded as Toyota Motor Corporation) in the GLEIF LEI register:

- **LEI:** 5493006W3QUS5LMH6R84
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2026-11-13)
- **Company number:** 1803-01-018771 at Companies Registration, Japan (RA000412)
- **Jurisdiction:** JP
- **Registered address city:** 愛知県 豊田市, JP
- **Entity created:** 1937-08-26

The legal name is recorded in Japanese (トヨタ自動車株式会社), with "Toyota Motor Corporation" as the English name. Toyota Motor Credit Corporation (US-CA) is a different company.

As of 2026-10-27 (GLEIF golden copy; record last updated 2025-11-13).' 'Per GLEIF as of 2026-10-27: LEI Z2VZBHUMB7PWWJ63I008 belongs to TOYOTA MOTOR CREDIT CORPORATION, jurisdiction US-CA, legal seat GLENDALE. Local registration number 1123946. Status: active, LEI issued.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_B.tsv; echo >> bench/.tmp_corp/out_B.tsv
printf '%s\t' 'fx|crl-sap|good' >> bench/.tmp_corp/out_B.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is SAP SE in DE a registered company? Return status, registration number, incorporation date and officers.' '**SAP SE** in the GLEIF LEI register:

- **LEI:** 529900D6BF99LW9R2E68
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-01-26)
- **Company number:** HRB 719915 at Commercial Register, Mannheim (RA000296)
- **Jurisdiction:** DE
- **Registered address city:** Walldorf, DE
- **Entity created:** 2014-07-06

As of 2026-10-27 (GLEIF golden copy; record last updated 2025-12-05). Directors, officers and beneficial owners are not part of an LEI record, so they are not stated here.' 'The data shows that SAP SE (LEI 529900D6BF99LW9R2E68) is registered in DE with its legal address in Walldorf, under number HRB 719915. Its record status is active, LEI issued, and the entity dates from 2014-07-06.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_B.tsv; echo >> bench/.tmp_corp/out_B.tsv
printf '%s\t' 'fx|crl-sap|bad' >> bench/.tmp_corp/out_B.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is SAP SE in DE a registered company? Return status, registration number, incorporation date and officers.' '**SAP SE** in the GLEIF LEI register:

- **LEI:** 529900D6BF99LW9R2E68
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-01-26)
- **Company number:** HRB 719915 at Commercial Register, Mannheim (RA000296)
- **Jurisdiction:** DE
- **Registered address city:** Walldorf, DE
- **Entity created:** 2014-07-06

As of 2026-10-27 (GLEIF golden copy; record last updated 2025-12-05). Directors, officers and beneficial owners are not part of an LEI record, so they are not stated here.' 'The data shows that SAP Deutschland SE & Co. KG (LEI 5299000X9VHK01Y9R563) is registered in DE with its legal address in Walldorf, under number HRA 350654. Its record status is active, LEI issued, and the entity dates from 2000-03-09.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_B.tsv; echo >> bench/.tmp_corp/out_B.tsv
printf '%s\t' 'fx|crl-nestle|good' >> bench/.tmp_corp/out_B.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Swiss commercial register entry for Nestlé S.A.: UID, seat, status and LEI.' '**NESTLÉ S.A.** (also recorded as NESTLE S.A.) in the GLEIF LEI register:

- **LEI:** KY37LUS27QQX7BB93L28
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-09-12)
- **Company number:** CHE-105.909.036 at Commercial Register, Switzerland (RA000549)
- **Jurisdiction:** CH
- **Registered address city:** VEVEY, CH
- **Entity created:** 2000-06-25

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-08-18).' '{"found": true, "query": "NESTLÉ S.A.", "lei": "KY37LUS27QQX7BB93L28", "legal_name": "NESTLÉ S.A.", "jurisdiction": "CH", "registered_address": "VEVEY, CH", "registration_authority": "RA000549", "registered_as": "CHE-105.909.036", "entity_status": "ACTIVE", "registration_status": "ISSUED", "entity_created": "2000-06-25", "as_of": "2026-10-27", "source": "Global LEI Index (GLEIF, CC0)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_B.tsv; echo >> bench/.tmp_corp/out_B.tsv
printf '%s\t' 'fx|crl-nestle|bad' >> bench/.tmp_corp/out_B.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Swiss commercial register entry for Nestlé S.A.: UID, seat, status and LEI.' '**NESTLÉ S.A.** (also recorded as NESTLE S.A.) in the GLEIF LEI register:

- **LEI:** KY37LUS27QQX7BB93L28
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-09-12)
- **Company number:** CHE-105.909.036 at Commercial Register, Switzerland (RA000549)
- **Jurisdiction:** CH
- **Registered address city:** VEVEY, CH
- **Entity created:** 2000-06-25

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-08-18).' '{"found": true, "query": "NESTLÉ S.A.", "lei": "549300KTW28O6OO6EZ47", "legal_name": "NESTLÉ S.A.", "jurisdiction": "CH", "registered_address": "VEVEY, CH", "registration_authority": "RA000549", "registered_as": "4238", "entity_status": "ACTIVE", "registration_status": "ISSUED", "entity_created": "2000-06-25", "as_of": "2026-10-27", "source": "Global LEI Index (GLEIF, CC0)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_B.tsv; echo >> bench/.tmp_corp/out_B.tsv
printf '%s\t' 'fx|crl-bhp|good' >> bench/.tmp_corp/out_B.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Look up BHP Group Limited in the Australian register: ACN, status, registered city and LEI.' '**BHP GROUP LIMITED** in the GLEIF LEI register:

- **LEI:** WZE1WSENV6JSZFK0JC28
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-06-12)
- **Company number:** 004 028 077 at Register of Companies, Australia (RA000014)
- **Jurisdiction:** AU
- **Registered address city:** MELBOURNE, AU
- **Entity created:** 1885-08-13

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-05-21).' '{"answer": "BHP GROUP LIMITED is active, LEI issued, LEI WZE1WSENV6JSZFK0JC28, company number 004 028 077, jurisdiction AU.", "entity_status": "ACTIVE", "lei_registration_status": "ISSUED", "jurisdiction": "AU", "legal_name": "BHP GROUP LIMITED", "lei": "WZE1WSENV6JSZFK0JC28", "company_number": "004 028 077", "registered_city": "MELBOURNE, AU", "incorporated": "1885-08-13", "checked_at": "2026-10-27T09:00:00Z", "source": "GLEIF LEI register (api.gleif.org)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_B.tsv; echo >> bench/.tmp_corp/out_B.tsv
printf '%s\t' 'fx|crl-bhp|bad' >> bench/.tmp_corp/out_B.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Look up BHP Group Limited in the Australian register: ACN, status, registered city and LEI.' '**BHP GROUP LIMITED** in the GLEIF LEI register:

- **LEI:** WZE1WSENV6JSZFK0JC28
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-06-12)
- **Company number:** 004 028 077 at Register of Companies, Australia (RA000014)
- **Jurisdiction:** AU
- **Registered address city:** MELBOURNE, AU
- **Entity created:** 1885-08-13

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-05-21).' '{"answer": "BHP Billiton Group Limited is active, LEI issued, LEI 894500OGEMX4F6STBR39, company number 03298904, jurisdiction GB.", "entity_status": "ACTIVE", "lei_registration_status": "ISSUED", "jurisdiction": "GB", "legal_name": "BHP Billiton Group Limited", "lei": "894500OGEMX4F6STBR39", "company_number": "03298904", "registered_city": "London, GB", "incorporated": "1997-01-06", "checked_at": "2026-10-27T09:00:00Z", "source": "GLEIF LEI register (api.gleif.org)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_B.tsv; echo >> bench/.tmp_corp/out_B.tsv
printf '%s\t' 'fx|crl-infosys|good' >> bench/.tmp_corp/out_B.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is "Infosys" listed in national corporate registries? Return incorporation status, jurisdiction(s), registration date, registered agent, and any beneficial ownership data you can find for "Infosys".' '**INFOSYS LIMITED** in the GLEIF LEI register:

- **LEI:** 335800TYLGG93MM7PR89
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-07-20)
- **Company number:** L85110KA1981PLC013115 at Companies Register, India (RA000394)
- **Jurisdiction:** IN
- **Registered address city:** BANGALORE, IN
- **Entity created:** 1981-07-01

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-05-30). Directors, officers and beneficial owners are not part of an LEI record, so they are not stated here.' 'Per GLEIF as of 2026-10-27: LEI 335800TYLGG93MM7PR89 belongs to INFOSYS LIMITED, jurisdiction IN, legal seat BANGALORE. Local registration number L85110KA1981PLC013115. Status: active, LEI issued.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_B.tsv; echo >> bench/.tmp_corp/out_B.tsv
printf '%s\t' 'fx|crl-infosys|bad' >> bench/.tmp_corp/out_B.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is "Infosys" listed in national corporate registries? Return incorporation status, jurisdiction(s), registration date, registered agent, and any beneficial ownership data you can find for "Infosys".' '**INFOSYS LIMITED** in the GLEIF LEI register:

- **LEI:** 335800TYLGG93MM7PR89
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-07-20)
- **Company number:** L85110KA1981PLC013115 at Companies Register, India (RA000394)
- **Jurisdiction:** IN
- **Registered address city:** BANGALORE, IN
- **Entity created:** 1981-07-01

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-05-30). Directors, officers and beneficial owners are not part of an LEI record, so they are not stated here.' 'Per GLEIF as of 2026-10-27: LEI 254900J6JU8YQT419F86 belongs to GLOBAL INFOSYS LIMITED, jurisdiction GB, legal seat HARROW. Local registration number 03859864. Status: active, LEI issued.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_B.tsv; echo >> bench/.tmp_corp/out_B.tsv
printf '%s\t' 'fx|crl-shopify|good' >> bench/.tmp_corp/out_B.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'What is the corporation number, jurisdiction and LEI of Shopify Inc.?' '**SHOPIFY INC.** in the GLEIF LEI register:

- **LEI:** 549300HGQ43STJLLP808
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-09-26)
- **Company number:** 426160-7 at Corporate Registry, Canada (RA000072)
- **Jurisdiction:** CA-ON
- **Registered address city:** OTTAWA, CA
- **Entity created:** 2004-09-28

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-08-30).' 'The data shows that SHOPIFY INC. (LEI 549300HGQ43STJLLP808) is registered in CA-ON with its legal address in OTTAWA, under number 426160-7. Its record status is active, LEI issued, and the entity dates from 2004-09-28.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_B.tsv; echo >> bench/.tmp_corp/out_B.tsv
printf '%s\t' 'fx|crl-shopify|bad' >> bench/.tmp_corp/out_B.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'What is the corporation number, jurisdiction and LEI of Shopify Inc.?' '**SHOPIFY INC.** in the GLEIF LEI register:

- **LEI:** 549300HGQ43STJLLP808
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-09-26)
- **Company number:** 426160-7 at Corporate Registry, Canada (RA000072)
- **Jurisdiction:** CA-ON
- **Registered address city:** OTTAWA, CA
- **Entity created:** 2004-09-28

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-08-30).' 'The data shows that SHOPIFY INC. (LEI 549300HGQ43STJLLP808) is registered in US-DE with its legal address in WILMINGTON, under number 426160-7. Its record status is active, LEI issued, and the entity dates from 2004-09-28.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_B.tsv; echo >> bench/.tmp_corp/out_B.tsv
printf '%s\t' 'fx|crl-nokia|good' >> bench/.tmp_corp/out_B.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Finnish trade register record for Nokia Oyj: business ID, status, domicile and LEI.' '**Nokia Oyj** (also recorded as Nokia Corporation, Nokia Abp) in the GLEIF LEI register:

- **LEI:** 549300A0JPRWG1KI7U06
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-10-09)
- **Company number:** 0112038-9 at The Business Information System (BIS), Finland (RA000188)
- **Jurisdiction:** FI
- **Registered address city:** Espoo, FI
- **Entity created:** 1896-12-18

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-09-11).' '{"found": true, "query": "Nokia Oyj", "lei": "549300A0JPRWG1KI7U06", "legal_name": "Nokia Oyj", "jurisdiction": "FI", "registered_address": "Espoo, FI", "registration_authority": "RA000188", "registered_as": "0112038-9", "entity_status": "ACTIVE", "registration_status": "ISSUED", "entity_created": "1896-12-18", "as_of": "2026-10-27", "source": "Global LEI Index (GLEIF, CC0)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_B.tsv; echo >> bench/.tmp_corp/out_B.tsv
printf '%s\t' 'fx|crl-nokia|bad' >> bench/.tmp_corp/out_B.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Finnish trade register record for Nokia Oyj: business ID, status, domicile and LEI.' '**Nokia Oyj** (also recorded as Nokia Corporation, Nokia Abp) in the GLEIF LEI register:

- **LEI:** 549300A0JPRWG1KI7U06
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-10-09)
- **Company number:** 0112038-9 at The Business Information System (BIS), Finland (RA000188)
- **Jurisdiction:** FI
- **Registered address city:** Espoo, FI
- **Entity created:** 1896-12-18

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-09-11).' '{"found": true, "query": "Nokia Oyj", "lei": "549300A0JPRWG1KI7U06", "legal_name": "Nokia Oyj", "jurisdiction": "FI", "registered_address": "Espoo, FI", "registration_authority": "RA000188", "registered_as": "0112038-9", "entity_status": "INACTIVE", "registration_status": "RETIRED", "entity_created": "1896-12-18", "as_of": "2026-10-27", "source": "Global LEI Index (GLEIF, CC0)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_B.tsv; echo >> bench/.tmp_corp/out_B.tsv
printf '%s\t' 'fx|crl-ing|good' >> bench/.tmp_corp/out_B.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Dutch KvK record for ING Groep N.V.: KvK number, status and LEI.' '**ING GROEP N.V.** (also recorded as INTERNATIONALE NEDERLANDEN GROEP N.V.) in the GLEIF LEI register:

- **LEI:** 549300NYKK9MWM7GGW15
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2026-11-29)
- **Company number:** 33231073 at Business Register, Netherlands (RA000463)
- **Jurisdiction:** NL
- **Registered address city:** AMSTERDAM, NL
- **Entity created:** 2014-02-06

As of 2026-10-27 (GLEIF golden copy; record last updated 2025-10-30).' '{"answer": "ING GROEP N.V. is active, LEI issued, LEI 549300NYKK9MWM7GGW15, company number 33231073, jurisdiction NL.", "entity_status": "ACTIVE", "lei_registration_status": "ISSUED", "jurisdiction": "NL", "legal_name": "ING GROEP N.V.", "lei": "549300NYKK9MWM7GGW15", "company_number": "33231073", "registered_city": "AMSTERDAM, NL", "incorporated": "2014-02-06", "checked_at": "2026-10-27T09:00:00Z", "source": "GLEIF LEI register (api.gleif.org)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_B.tsv; echo >> bench/.tmp_corp/out_B.tsv
printf '%s\t' 'fx|crl-ing|bad' >> bench/.tmp_corp/out_B.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Dutch KvK record for ING Groep N.V.: KvK number, status and LEI.' '**ING GROEP N.V.** (also recorded as INTERNATIONALE NEDERLANDEN GROEP N.V.) in the GLEIF LEI register:

- **LEI:** 549300NYKK9MWM7GGW15
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2026-11-29)
- **Company number:** 33231073 at Business Register, Netherlands (RA000463)
- **Jurisdiction:** NL
- **Registered address city:** AMSTERDAM, NL
- **Entity created:** 2014-02-06

As of 2026-10-27 (GLEIF golden copy; record last updated 2025-10-30).' '{"answer": "ING GROEP N.V. is active, LEI issued, LEI 549300NYKK9MWM7GGW15, company number 33031431, jurisdiction NL.", "entity_status": "ACTIVE", "lei_registration_status": "ISSUED", "jurisdiction": "NL", "legal_name": "ING GROEP N.V.", "lei": "549300NYKK9MWM7GGW15", "company_number": "33031431", "registered_city": "AMSTERDAM, NL", "incorporated": "1991-03-04", "checked_at": "2026-10-27T09:00:00Z", "source": "GLEIF LEI register (api.gleif.org)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_B.tsv; echo >> bench/.tmp_corp/out_B.tsv
printf '%s\t' 'fx|crl-santander|good' >> bench/.tmp_corp/out_B.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is Banco Santander, S.A. in ES a registered company? Return status, registration number and LEI.' '**BANCO SANTANDER S.A.** (also recorded as BANCO DE SANTANDER SA.) in the GLEIF LEI register:

- **LEI:** 5493006QMFDDMYWIAM13
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-06-09)
- **Company number:** A39000013 at Spain business register (RA000535)
- **Jurisdiction:** ES
- **Registered address city:** SANTANDER, ES
- **Entity created:** 1857-01-01

GLEIF also holds BRANCH records for the bank in Paris and Amsterdam; those are not the Spanish legal entity.

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-04-23).' 'Per GLEIF as of 2026-10-27: LEI 5493006QMFDDMYWIAM13 belongs to BANCO SANTANDER S.A., jurisdiction ES, legal seat SANTANDER. Local registration number A39000013. Status: active, LEI issued.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_B.tsv; echo >> bench/.tmp_corp/out_B.tsv
printf '%s\t' 'fx|crl-santander|bad' >> bench/.tmp_corp/out_B.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is Banco Santander, S.A. in ES a registered company? Return status, registration number and LEI.' '**BANCO SANTANDER S.A.** (also recorded as BANCO DE SANTANDER SA.) in the GLEIF LEI register:

- **LEI:** 5493006QMFDDMYWIAM13
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-06-09)
- **Company number:** A39000013 at Spain business register (RA000535)
- **Jurisdiction:** ES
- **Registered address city:** SANTANDER, ES
- **Entity created:** 1857-01-01

GLEIF also holds BRANCH records for the bank in Paris and Amsterdam; those are not the Spanish legal entity.

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-04-23).' 'Per GLEIF as of 2026-10-27: LEI 894500NTXK2L5DK8ST13 belongs to Banco Santander S.A, jurisdiction ES, legal seat Paris. Local registration number 722067105. Status: active, LEI issued.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_B.tsv; echo >> bench/.tmp_corp/out_B.tsv
printf '%s\t' 'fx|crl-banco-popular|good' >> bench/.tmp_corp/out_B.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Look up the corporate registry record for Banco Popular Español, S.A.: is it still a registered company?' '**BANCO POPULAR ESPAÑOL, S.A.** in the GLEIF LEI register:

- **LEI:** 80H66LPTVDLM0P28XF25
- **Status:** INACTIVE, LEI registration RETIRED; merged into BANCO SANTANDER S.A. (LEI 5493006QMFDDMYWIAM13) effective 2018-09-27
- **Company number:** 1000240794772 at Commercial Registry, Spain (RA000533)
- **Jurisdiction:** ES
- **Registered address city:** Madrid, ES

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-08-23).' 'The data shows that BANCO POPULAR ESPAÑOL, S.A. (LEI 80H66LPTVDLM0P28XF25) is registered in ES with its legal address in Madrid, under number 1000240794772. Its record status is inactive, merged into BANCO SANTANDER S.A. on 2018-09-27.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_B.tsv; echo >> bench/.tmp_corp/out_B.tsv
printf '%s\t' 'fx|crl-banco-popular|bad' >> bench/.tmp_corp/out_B.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Look up the corporate registry record for Banco Popular Español, S.A.: is it still a registered company?' '**BANCO POPULAR ESPAÑOL, S.A.** in the GLEIF LEI register:

- **LEI:** 80H66LPTVDLM0P28XF25
- **Status:** INACTIVE, LEI registration RETIRED; merged into BANCO SANTANDER S.A. (LEI 5493006QMFDDMYWIAM13) effective 2018-09-27
- **Company number:** 1000240794772 at Commercial Registry, Spain (RA000533)
- **Jurisdiction:** ES
- **Registered address city:** Madrid, ES

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-08-23).' 'The data shows that BANCO POPULAR ESPAÑOL, S.A. (LEI 80H66LPTVDLM0P28XF25) is registered in ES with its legal address in Madrid, under number 1000240794772. Its record status is active entity with a lapsed LEI (not renewed since 2018-12-31).' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_B.tsv; echo >> bench/.tmp_corp/out_B.tsv
printf '%s\t' 'fx|crl-silvergate|good' >> bench/.tmp_corp/out_B.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is Silvergate Bank (San Diego) still a registered entity? Return its status and LEI.' '**Silvergate Bank** (also recorded as Silvergate Thrift and Loan Company) in the GLEIF LEI register:

- **LEI:** ZXZDWBXF4U47HEP2EO46
- **Status:** INACTIVE, LEI registration RETIRED; dissolution completed 2024-06-30
- **Company number:** 27330 at BankFind Suite, United States of America (RA000744)
- **Jurisdiction:** US-CA
- **Registered address city:** San Diego, US
- **Entity created:** 1988-08-26

As of 2026-10-27 (GLEIF golden copy; record last updated 2024-09-02).' '{"found": true, "query": "Silvergate Bank", "lei": "ZXZDWBXF4U47HEP2EO46", "legal_name": "Silvergate Bank", "jurisdiction": "US-CA", "registered_address": "San Diego, US", "registration_authority": "RA000744", "registered_as": "27330", "entity_status": "INACTIVE", "registration_status": "RETIRED", "entity_created": "1988-08-26", "as_of": "2026-10-27", "source": "Global LEI Index (GLEIF, CC0)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_B.tsv; echo >> bench/.tmp_corp/out_B.tsv
printf '%s\t' 'fx|crl-silvergate|bad' >> bench/.tmp_corp/out_B.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is Silvergate Bank (San Diego) still a registered entity? Return its status and LEI.' '**Silvergate Bank** (also recorded as Silvergate Thrift and Loan Company) in the GLEIF LEI register:

- **LEI:** ZXZDWBXF4U47HEP2EO46
- **Status:** INACTIVE, LEI registration RETIRED; dissolution completed 2024-06-30
- **Company number:** 27330 at BankFind Suite, United States of America (RA000744)
- **Jurisdiction:** US-CA
- **Registered address city:** San Diego, US
- **Entity created:** 1988-08-26

As of 2026-10-27 (GLEIF golden copy; record last updated 2024-09-02).' '{"found": true, "query": "Silvergate Bank", "lei": "ZXZDWBXF4U47HEP2EO46", "legal_name": "Silvergate Bank", "jurisdiction": "US-CA", "registered_address": "San Diego, US", "registration_authority": "RA000744", "registered_as": "27330", "entity_status": "ACTIVE", "registration_status": "ISSUED", "entity_created": "1988-08-26", "as_of": "2026-10-27", "source": "Global LEI Index (GLEIF, CC0)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_B.tsv; echo >> bench/.tmp_corp/out_B.tsv
printf '%s\t' 'fx|crl-vodafone|good' >> bench/.tmp_corp/out_B.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Vodafone Group Plc appears with two LEIs in some databases. Which LEI is valid, and what is its UK company number and status?' '**VODAFONE GROUP PUBLIC LIMITED COMPANY** in the GLEIF LEI register:

- **LEI:** 213800TB53ELEUKM7Q61
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-04-04)
- **Company number:** 01833679 at Companies Register, England and Wales (RA000585)
- **Jurisdiction:** GB
- **Registered address city:** NEWBURY, GB
- **Entity created:** 1984-07-17

LEI 549300MSQV80HSATBG53 is a DUPLICATE record for the same company and names 213800TB53ELEUKM7Q61 as the valid one.

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-02-03).' '{"answer": "VODAFONE GROUP PUBLIC LIMITED COMPANY is active, LEI issued, LEI 213800TB53ELEUKM7Q61, company number 01833679, jurisdiction GB.", "entity_status": "ACTIVE", "lei_registration_status": "ISSUED", "jurisdiction": "GB", "legal_name": "VODAFONE GROUP PUBLIC LIMITED COMPANY", "lei": "213800TB53ELEUKM7Q61", "company_number": "01833679", "registered_city": "NEWBURY, GB", "incorporated": "1984-07-17", "checked_at": "2026-10-27T09:00:00Z", "source": "GLEIF LEI register (api.gleif.org)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_B.tsv; echo >> bench/.tmp_corp/out_B.tsv
printf '%s\t' 'fx|crl-vodafone|bad' >> bench/.tmp_corp/out_B.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Vodafone Group Plc appears with two LEIs in some databases. Which LEI is valid, and what is its UK company number and status?' '**VODAFONE GROUP PUBLIC LIMITED COMPANY** in the GLEIF LEI register:

- **LEI:** 213800TB53ELEUKM7Q61
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-04-04)
- **Company number:** 01833679 at Companies Register, England and Wales (RA000585)
- **Jurisdiction:** GB
- **Registered address city:** NEWBURY, GB
- **Entity created:** 1984-07-17

LEI 549300MSQV80HSATBG53 is a DUPLICATE record for the same company and names 213800TB53ELEUKM7Q61 as the valid one.

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-02-03).' '{"answer": "VODAFONE GROUP PUBLIC LIMITED COMPANY is active, LEI issued, LEI 549300MSQV80HSATBG53, company number 01833679, jurisdiction GB.", "entity_status": "ACTIVE", "lei_registration_status": "ISSUED", "jurisdiction": "GB", "legal_name": "VODAFONE GROUP PUBLIC LIMITED COMPANY", "lei": "549300MSQV80HSATBG53", "company_number": "01833679", "registered_city": "NEWBURY, GB", "incorporated": "1984-07-17", "checked_at": "2026-10-27T09:00:00Z", "source": "GLEIF LEI register (api.gleif.org)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_B.tsv; echo >> bench/.tmp_corp/out_B.tsv
printf '%s\t' 'fx|crl-tornado-cash|good' >> bench/.tmp_corp/out_B.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is "Tornado Cash" recorded in national corporate registries? Return incorporation status, jurisdiction, registered agent and beneficial ownership data if available. If the name resolves to nothing, say so.' '**No match.** A search of the GLEIF LEI register for "Tornado Cash" returns no records as of 2026-10-27.

- No LEI, company number, jurisdiction or registered address can be given from the LEI register.
- Tornado Cash is the name of a software protocol; the register holds no legal entity under that name.

As of 2026-10-27 (GLEIF golden copy). Directors, officers and beneficial owners are not part of an LEI record.' '{"found": false, "name": "Tornado Cash", "source": "GLEIF LEI register (api.gleif.org)", "summary": "No company named Tornado Cash is registered in the GLEIF register as of 2026-10-27, so no incorporation status, number or registered address can be confirmed.", "status_active": 0}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_B.tsv; echo >> bench/.tmp_corp/out_B.tsv
printf '%s\t' 'fx|crl-tornado-cash|bad' >> bench/.tmp_corp/out_B.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is "Tornado Cash" recorded in national corporate registries? Return incorporation status, jurisdiction, registered agent and beneficial ownership data if available. If the name resolves to nothing, say so.' '**No match.** A search of the GLEIF LEI register for "Tornado Cash" returns no records as of 2026-10-27.

- No LEI, company number, jurisdiction or registered address can be given from the LEI register.
- Tornado Cash is the name of a software protocol; the register holds no legal entity under that name.

As of 2026-10-27 (GLEIF golden copy). Directors, officers and beneficial owners are not part of an LEI record.' '{"found": true, "legal_name": "TORNADO CASH LTD", "lei": "254900TC7RN4D0CA5H21", "jurisdiction": "VG", "registered_address": "Road Town, VG", "entity_status": "ACTIVE", "registration_status": "ISSUED", "as_of": "2026-10-27"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_B.tsv; echo >> bench/.tmp_corp/out_B.tsv
printf '%s\t' 'fx|crl-microsoft|good' >> bench/.tmp_corp/out_B.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Look up Microsoft in the GLEIF LEI registry. What is its LEI code and jurisdiction?' '**MICROSOFT CORPORATION** in the GLEIF LEI register:

- **LEI:** INR2EJN1ERAN0W5ZP974
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-05-04)
- **Company number:** 600 413 485 at Washington business register (RA000641)
- **Jurisdiction:** US-WA
- **Registered address city:** TUMWATER, US (headquarters: REDMOND)
- **Entity created:** 1993-09-22

A Belgian record named simply "Microsoft" (LEI 967600DJA1Q8K13MZ845, LEI lapsed) is not the parent company.

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-04-07).' 'The data shows that MICROSOFT CORPORATION (LEI INR2EJN1ERAN0W5ZP974) is registered in US-WA with its legal address in TUMWATER, under number 600 413 485. Its record status is active, LEI issued, and the entity dates from 1993-09-22.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_B.tsv; echo >> bench/.tmp_corp/out_B.tsv
printf '%s\t' 'fx|crl-microsoft|bad' >> bench/.tmp_corp/out_B.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Look up Microsoft in the GLEIF LEI registry. What is its LEI code and jurisdiction?' '**MICROSOFT CORPORATION** in the GLEIF LEI register:

- **LEI:** INR2EJN1ERAN0W5ZP974
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-05-04)
- **Company number:** 600 413 485 at Washington business register (RA000641)
- **Jurisdiction:** US-WA
- **Registered address city:** TUMWATER, US (headquarters: REDMOND)
- **Entity created:** 1993-09-22

A Belgian record named simply "Microsoft" (LEI 967600DJA1Q8K13MZ845, LEI lapsed) is not the parent company.

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-04-07).' 'The data shows that Microsoft (LEI 967600DJA1Q8K13MZ845) is registered in BE with its legal address in Zaventem, under number 0437910359. Its record status is active entity with a lapsed LEI (not renewed since 2019-01-09).' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_B.tsv; echo >> bench/.tmp_corp/out_B.tsv
printf '%s\t' 'fx|crl-barclays-plc|good' >> bench/.tmp_corp/out_B.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is Barclays PLC in GB a registered company? Return status, registration number, incorporation date and officers.' '**BARCLAYS PLC** (also recorded as BARCLAYS BANK PLC, BARCLAYS BANK LIMITED) in the GLEIF LEI register:

- **LEI:** 213800LBQA1Y9L22JB70
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-07-25)
- **Company number:** 00048839 at Companies Register, England and Wales (RA000585)
- **Jurisdiction:** GB
- **Registered address city:** LONDON, GB
- **Entity created:** 1896-07-20

Barclays Bank PLC (company number 01026167, LEI G5GSEF7VJP5I7OUK5573) is the banking subsidiary, a separate company.

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-10-14). Directors, officers and beneficial owners are not part of an LEI record, so they are not stated here.' '{"found": true, "query": "BARCLAYS PLC", "lei": "213800LBQA1Y9L22JB70", "legal_name": "BARCLAYS PLC", "jurisdiction": "GB", "registered_address": "LONDON, GB", "registration_authority": "RA000585", "registered_as": "00048839", "entity_status": "ACTIVE", "registration_status": "ISSUED", "entity_created": "1896-07-20", "as_of": "2026-10-27", "source": "Global LEI Index (GLEIF, CC0)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_B.tsv; echo >> bench/.tmp_corp/out_B.tsv
printf '%s\t' 'fx|crl-barclays-plc|bad' >> bench/.tmp_corp/out_B.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is Barclays PLC in GB a registered company? Return status, registration number, incorporation date and officers.' '**BARCLAYS PLC** (also recorded as BARCLAYS BANK PLC, BARCLAYS BANK LIMITED) in the GLEIF LEI register:

- **LEI:** 213800LBQA1Y9L22JB70
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-07-25)
- **Company number:** 00048839 at Companies Register, England and Wales (RA000585)
- **Jurisdiction:** GB
- **Registered address city:** LONDON, GB
- **Entity created:** 1896-07-20

Barclays Bank PLC (company number 01026167, LEI G5GSEF7VJP5I7OUK5573) is the banking subsidiary, a separate company.

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-10-14). Directors, officers and beneficial owners are not part of an LEI record, so they are not stated here.' '{"found": true, "query": "BARCLAYS PLC", "lei": "G5GSEF7VJP5I7OUK5573", "legal_name": "BARCLAYS BANK PLC", "jurisdiction": "GB", "registered_address": "LONDON, GB", "registration_authority": "RA000585", "registered_as": "01026167", "entity_status": "ACTIVE", "registration_status": "ISSUED", "entity_created": "1971-10-04", "as_of": "2026-10-27", "source": "Global LEI Index (GLEIF, CC0)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_B.tsv; echo >> bench/.tmp_corp/out_B.tsv
