printf '%s\t' 'ho|ho-openai|good' >> bench/.tmp_corp/out_D.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is "OpenAI" listed in national corporate registries? Return incorporation status, jurisdiction(s), registration date, registered agent, and any beneficial ownership data you can find for "OpenAI".

(Route by intent: names a company and asks for its official national corporate register record.)' '**OPENAI OPCO, LLC** in the GLEIF LEI register:

- **LEI:** 984500C7AD3A48B9FP18
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-02-27)
- **Company number:** 7063675 at Delaware business register (RA000602)
- **Jurisdiction:** US-DE
- **Registered address city:** WILMINGTON, US (headquarters: SAN FRANCISCO)
- **Entity created:** 2018-09-19

OpenAI Ireland Limited (LEI 9845004F11A8N695DD79, Dublin) is a separate entity with its own record.

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-02-19). Directors, officers and beneficial owners are not part of an LEI record, so they are not stated here.' '{"answer": "OPENAI OPCO, LLC is active, LEI issued, LEI 984500C7AD3A48B9FP18, company number 7063675, jurisdiction US-DE.", "entity_status": "ACTIVE", "lei_registration_status": "ISSUED", "jurisdiction": "US-DE", "legal_name": "OPENAI OPCO, LLC", "lei": "984500C7AD3A48B9FP18", "company_number": "7063675", "registered_city": "WILMINGTON, US", "incorporated": "2018-09-19", "checked_at": "2026-10-27T09:00:00Z", "source": "GLEIF LEI register (api.gleif.org)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_D.tsv; echo >> bench/.tmp_corp/out_D.tsv
printf '%s\t' 'ho|ho-openai|bad' >> bench/.tmp_corp/out_D.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is "OpenAI" listed in national corporate registries? Return incorporation status, jurisdiction(s), registration date, registered agent, and any beneficial ownership data you can find for "OpenAI".

(Route by intent: names a company and asks for its official national corporate register record.)' '**OPENAI OPCO, LLC** in the GLEIF LEI register:

- **LEI:** 984500C7AD3A48B9FP18
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-02-27)
- **Company number:** 7063675 at Delaware business register (RA000602)
- **Jurisdiction:** US-DE
- **Registered address city:** WILMINGTON, US (headquarters: SAN FRANCISCO)
- **Entity created:** 2018-09-19

OpenAI Ireland Limited (LEI 9845004F11A8N695DD79, Dublin) is a separate entity with its own record.

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-02-19). Directors, officers and beneficial owners are not part of an LEI record, so they are not stated here.' '{"answer": "OPENAI OPCO, LLC is active, LEI issued, LEI 984500C7AD3A48B9FP18, company number 7063675, jurisdiction US-CA.", "entity_status": "ACTIVE", "lei_registration_status": "ISSUED", "jurisdiction": "US-CA", "legal_name": "OPENAI OPCO, LLC", "lei": "984500C7AD3A48B9FP18", "company_number": "7063675", "registered_city": "SAN FRANCISCO, US", "incorporated": "2018-09-19", "checked_at": "2026-10-27T09:00:00Z", "source": "GLEIF LEI register (api.gleif.org)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_D.tsv; echo >> bench/.tmp_corp/out_D.tsv
printf '%s\t' 'ho|ho-alibaba|good' >> bench/.tmp_corp/out_D.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is Alibaba Group Holding Limited registered in the Cayman Islands? Give its registration number, status and LEI.' '**Alibaba Group Holding Limited** in the GLEIF LEI register:

- **LEI:** 5493001NTNQJDH60PM02
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-06-27)
- **Company number:** 90722 at Registry of Companies, Cayman Islands (RA000086)
- **Jurisdiction:** KY
- **Registered address city:** George Town, KY (headquarters: Hong Kong)
- **Entity created:** 1999-06-28

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-04-28).' 'Per GLEIF as of 2026-10-27: LEI 5493001NTNQJDH60PM02 belongs to Alibaba Group Holding Limited, jurisdiction KY, legal seat George Town. Local registration number 90722. Status: active, LEI issued.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_D.tsv; echo >> bench/.tmp_corp/out_D.tsv
printf '%s\t' 'ho|ho-alibaba|bad' >> bench/.tmp_corp/out_D.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is Alibaba Group Holding Limited registered in the Cayman Islands? Give its registration number, status and LEI.' '**Alibaba Group Holding Limited** in the GLEIF LEI register:

- **LEI:** 5493001NTNQJDH60PM02
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-06-27)
- **Company number:** 90722 at Registry of Companies, Cayman Islands (RA000086)
- **Jurisdiction:** KY
- **Registered address city:** George Town, KY (headquarters: Hong Kong)
- **Entity created:** 1999-06-28

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-04-28).' 'Per GLEIF as of 2026-10-27: LEI 5493001NTNQJDH60PM02 belongs to Alibaba Group Holding Limited, jurisdiction HK, legal seat Hong Kong. Local registration number 90722. Status: active, LEI issued.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_D.tsv; echo >> bench/.tmp_corp/out_D.tsv
printf '%s\t' 'ho|ho-sanofi|good' >> bench/.tmp_corp/out_D.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Look up the French register record for Sanofi: SIREN, status, registered city and LEI.' '**SANOFI** in the GLEIF LEI register:

- **LEI:** 549300E9PC51EN656011
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-09-02)
- **Company number:** 395 030 844 at Register of Commerce and Companies, France (RA000192)
- **Jurisdiction:** FR
- **Registered address city:** PARIS, FR
- **Entity created:** 1994-05-18

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-07-17).' 'The data shows that SANOFI (LEI 549300E9PC51EN656011) is registered in FR with its legal address in PARIS, under number 395 030 844. Its record status is active, LEI issued, and the entity dates from 1994-05-18.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_D.tsv; echo >> bench/.tmp_corp/out_D.tsv
printf '%s\t' 'ho|ho-sanofi|bad' >> bench/.tmp_corp/out_D.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Look up the French register record for Sanofi: SIREN, status, registered city and LEI.' '**SANOFI** in the GLEIF LEI register:

- **LEI:** 549300E9PC51EN656011
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-09-02)
- **Company number:** 395 030 844 at Register of Commerce and Companies, France (RA000192)
- **Jurisdiction:** FR
- **Registered address city:** PARIS, FR
- **Entity created:** 1994-05-18

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-07-17).' 'The data shows that SANOFI BELGIUM (LEI 549300R1WE1M15K65C96) is registered in BE with its legal address in MACHELEN, under number 0464.435.901. Its record status is active, LEI issued, and the entity dates from 1998-10-27.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_D.tsv; echo >> bench/.tmp_corp/out_D.tsv
printf '%s\t' 'ho|ho-novartis|good' >> bench/.tmp_corp/out_D.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Look up Novartis AG in the GLEIF LEI registry. What is its LEI code and jurisdiction?' '**NOVARTIS AG** in the GLEIF LEI register:

- **LEI:** 5493007HIVTX6SY6XD66
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2026-12-14)
- **Company number:** CHE-103.867.266 at UID-Register, Liechtenstein (RA000548)
- **Jurisdiction:** CH
- **Registered address city:** Basel, CH
- **Entity created:** 2017-02-25

As of 2026-10-27 (GLEIF golden copy; record last updated 2025-11-03).' '{"found": true, "query": "NOVARTIS AG", "lei": "5493007HIVTX6SY6XD66", "legal_name": "NOVARTIS AG", "jurisdiction": "CH", "registered_address": "Basel, CH", "registration_authority": "RA000548", "registered_as": "CHE-103.867.266", "entity_status": "ACTIVE", "registration_status": "ISSUED", "entity_created": "2017-02-25", "as_of": "2026-10-27", "source": "Global LEI Index (GLEIF, CC0)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_D.tsv; echo >> bench/.tmp_corp/out_D.tsv
printf '%s\t' 'ho|ho-novartis|bad' >> bench/.tmp_corp/out_D.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Look up Novartis AG in the GLEIF LEI registry. What is its LEI code and jurisdiction?' '**NOVARTIS AG** in the GLEIF LEI register:

- **LEI:** 5493007HIVTX6SY6XD66
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2026-12-14)
- **Company number:** CHE-103.867.266 at UID-Register, Liechtenstein (RA000548)
- **Jurisdiction:** CH
- **Registered address city:** Basel, CH
- **Entity created:** 2017-02-25

As of 2026-10-27 (GLEIF golden copy; record last updated 2025-11-03).' '{"found": true, "query": "NOVARTIS AG", "lei": "549300KOEGEOVTQF6R51", "legal_name": "Novartis International AG", "jurisdiction": "CH", "registered_address": "Basel, CH", "registration_authority": "RA000548", "registered_as": "CHE-106.054.058", "entity_status": "ACTIVE", "registration_status": "ISSUED", "entity_created": "1989-12-13", "as_of": "2026-10-27", "source": "Global LEI Index (GLEIF, CC0)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_D.tsv; echo >> bench/.tmp_corp/out_D.tsv
printf '%s\t' 'ho|ho-boston-sci|good' >> bench/.tmp_corp/out_D.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Corporate registry record for Boston Scientific Corporation: state of incorporation, file number, status and LEI.' '**BOSTON SCIENTIFIC CORPORATION** in the GLEIF LEI register:

- **LEI:** Y6ZDD9FP4P8JSSJMW954
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-10-19)
- **Company number:** 874815 at Delaware business register (RA000602)
- **Jurisdiction:** US-DE
- **Registered address city:** WILMINGTON, US (headquarters: MALBOROUGH)
- **Entity created:** 1979-06-22

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-09-25).' '{"answer": "BOSTON SCIENTIFIC CORPORATION is active, LEI issued, LEI Y6ZDD9FP4P8JSSJMW954, company number 874815, jurisdiction US-DE.", "entity_status": "ACTIVE", "lei_registration_status": "ISSUED", "jurisdiction": "US-DE", "legal_name": "BOSTON SCIENTIFIC CORPORATION", "lei": "Y6ZDD9FP4P8JSSJMW954", "company_number": "874815", "registered_city": "WILMINGTON, US", "incorporated": "1979-06-22", "checked_at": "2026-10-27T09:00:00Z", "source": "GLEIF LEI register (api.gleif.org)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_D.tsv; echo >> bench/.tmp_corp/out_D.tsv
printf '%s\t' 'ho|ho-boston-sci|bad' >> bench/.tmp_corp/out_D.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Corporate registry record for Boston Scientific Corporation: state of incorporation, file number, status and LEI.' '**BOSTON SCIENTIFIC CORPORATION** in the GLEIF LEI register:

- **LEI:** Y6ZDD9FP4P8JSSJMW954
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-10-19)
- **Company number:** 874815 at Delaware business register (RA000602)
- **Jurisdiction:** US-DE
- **Registered address city:** WILMINGTON, US (headquarters: MALBOROUGH)
- **Entity created:** 1979-06-22

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-09-25).' '{"answer": "BOSTON SCIENTIFIC BENELUX is active, LEI issued, LEI 6994009IMJ3SSNAVDI82, company number 0450258756, jurisdiction BE.", "entity_status": "ACTIVE", "lei_registration_status": "ISSUED", "jurisdiction": "BE", "legal_name": "BOSTON SCIENTIFIC BENELUX", "lei": "6994009IMJ3SSNAVDI82", "company_number": "0450258756", "registered_city": "Machelen (Brab.), BE", "incorporated": "1993-06-01", "checked_at": "2026-10-27T09:00:00Z", "source": "GLEIF LEI register (api.gleif.org)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_D.tsv; echo >> bench/.tmp_corp/out_D.tsv
printf '%s\t' 'ho|ho-cs-schweiz|good' >> bench/.tmp_corp/out_D.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is Credit Suisse (Schweiz) AG still registered in Zurich? If not, what succeeded it?' '**Credit Suisse (Schweiz) AG** (also recorded as Credit Suisse (Suisse) SA, Credit Suisse (Svizzera) SA) in the GLEIF LEI register:

- **LEI:** 549300CWR0W0BCS9Q144
- **Status:** INACTIVE, LEI registration RETIRED; merged into UBS Switzerland AG (LEI 549300WOIFUSNYH0FL22) effective 2024-07-01
- **Company number:** CHE-166.233.400 at Commercial Register, Switzerland (RA000549)
- **Jurisdiction:** CH
- **Registered address city:** ZURICH, CH
- **Entity created:** 2015-04-29

As of 2026-10-27 (GLEIF golden copy; record last updated 2024-07-02).' 'Per GLEIF as of 2026-10-27: LEI 549300CWR0W0BCS9Q144 belongs to Credit Suisse (Schweiz) AG, jurisdiction CH, legal seat ZURICH. Local registration number CHE-166.233.400. Status: inactive, merged into UBS Switzerland AG on 2024-07-01.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_D.tsv; echo >> bench/.tmp_corp/out_D.tsv
printf '%s\t' 'ho|ho-cs-schweiz|bad' >> bench/.tmp_corp/out_D.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is Credit Suisse (Schweiz) AG still registered in Zurich? If not, what succeeded it?' '**Credit Suisse (Schweiz) AG** (also recorded as Credit Suisse (Suisse) SA, Credit Suisse (Svizzera) SA) in the GLEIF LEI register:

- **LEI:** 549300CWR0W0BCS9Q144
- **Status:** INACTIVE, LEI registration RETIRED; merged into UBS Switzerland AG (LEI 549300WOIFUSNYH0FL22) effective 2024-07-01
- **Company number:** CHE-166.233.400 at Commercial Register, Switzerland (RA000549)
- **Jurisdiction:** CH
- **Registered address city:** ZURICH, CH
- **Entity created:** 2015-04-29

As of 2026-10-27 (GLEIF golden copy; record last updated 2024-07-02).' 'Per GLEIF as of 2026-10-27: LEI 549300CWR0W0BCS9Q144 belongs to Credit Suisse (Schweiz) AG, jurisdiction CH, legal seat ZURICH. Local registration number CHE-166.233.400. Status: active, LEI issued.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_D.tsv; echo >> bench/.tmp_corp/out_D.tsv
printf '%s\t' 'ho|ho-ubs-group|good' >> bench/.tmp_corp/out_D.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is UBS Group AG in CH a registered company? Return status, registration number, incorporation date and officers.' '**UBS Group AG** (also recorded as UBS GROUP INC., UBS GROUP SA) in the GLEIF LEI register:

- **LEI:** 549300SZJ9VS8SGXAN81
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-01-12)
- **Company number:** CHE-395.345.924 at Commercial Register, Switzerland (RA000549)
- **Jurisdiction:** CH
- **Registered address city:** Zurich, CH
- **Entity created:** 2014-06-10

As of 2026-10-27 (GLEIF golden copy; record last updated 2025-12-29). Directors, officers and beneficial owners are not part of an LEI record, so they are not stated here.' 'The data shows that UBS Group AG (LEI 549300SZJ9VS8SGXAN81) is registered in CH with its legal address in Zurich, under number CHE-395.345.924. Its record status is active, LEI issued, and the entity dates from 2014-06-10.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_D.tsv; echo >> bench/.tmp_corp/out_D.tsv
printf '%s\t' 'ho|ho-ubs-group|bad' >> bench/.tmp_corp/out_D.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is UBS Group AG in CH a registered company? Return status, registration number, incorporation date and officers.' '**UBS Group AG** (also recorded as UBS GROUP INC., UBS GROUP SA) in the GLEIF LEI register:

- **LEI:** 549300SZJ9VS8SGXAN81
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-01-12)
- **Company number:** CHE-395.345.924 at Commercial Register, Switzerland (RA000549)
- **Jurisdiction:** CH
- **Registered address city:** Zurich, CH
- **Entity created:** 2014-06-10

As of 2026-10-27 (GLEIF golden copy; record last updated 2025-12-29). Directors, officers and beneficial owners are not part of an LEI record, so they are not stated here.' 'The data shows that UBS AG (LEI BFM8T61CT2L1QCEMIK50) is registered in CH with its legal address in Zurich, under number CHE-101.329.561. Its record status is active, LEI issued, and the entity dates from 1978-02-28.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_D.tsv; echo >> bench/.tmp_corp/out_D.tsv
printf '%s\t' 'ho|ho-hsbc-bank|good' >> bench/.tmp_corp/out_D.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'UK Companies House record for HSBC Bank plc: company number, status and LEI.' '**HSBC BANK PLC** (also recorded as MIDLAND BANK PUBLIC LIMITED COMPANY, MIDLAND BANK LIMITED) in the GLEIF LEI register:

- **LEI:** MP6I5ZYZBEU3UXPYFY54
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-04-30)
- **Company number:** 00014259 at Companies Register, England and Wales (RA000585)
- **Jurisdiction:** GB
- **Registered address city:** LONDON, GB
- **Entity created:** 1880-07-01

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-10-12).' '{"found": true, "query": "HSBC BANK PLC", "lei": "MP6I5ZYZBEU3UXPYFY54", "legal_name": "HSBC BANK PLC", "jurisdiction": "GB", "registered_address": "LONDON, GB", "registration_authority": "RA000585", "registered_as": "00014259", "entity_status": "ACTIVE", "registration_status": "ISSUED", "entity_created": "1880-07-01", "as_of": "2026-10-27", "source": "Global LEI Index (GLEIF, CC0)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_D.tsv; echo >> bench/.tmp_corp/out_D.tsv
printf '%s\t' 'ho|ho-hsbc-bank|bad' >> bench/.tmp_corp/out_D.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'UK Companies House record for HSBC Bank plc: company number, status and LEI.' '**HSBC BANK PLC** (also recorded as MIDLAND BANK PUBLIC LIMITED COMPANY, MIDLAND BANK LIMITED) in the GLEIF LEI register:

- **LEI:** MP6I5ZYZBEU3UXPYFY54
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-04-30)
- **Company number:** 00014259 at Companies Register, England and Wales (RA000585)
- **Jurisdiction:** GB
- **Registered address city:** LONDON, GB
- **Entity created:** 1880-07-01

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-10-12).' '{"found": true, "query": "HSBC BANK PLC", "lei": "21380081EP12LC86CB82", "legal_name": "HSBC UK BANK PLC", "jurisdiction": "GB", "registered_address": "BIRMINGHAM, GB", "registration_authority": "RA000585", "registered_as": "09928412", "entity_status": "ACTIVE", "registration_status": "ISSUED", "entity_created": "2015-12-23", "as_of": "2026-10-27", "source": "Global LEI Index (GLEIF, CC0)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_D.tsv; echo >> bench/.tmp_corp/out_D.tsv
printf '%s\t' 'ho|ho-google|good' >> bench/.tmp_corp/out_D.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Look up Google LLC in the global LEI corporate registry. What is its LEI code?' '**GOOGLE LLC** in the GLEIF LEI register:

- **LEI:** 7ZW8QJWVPR4P1J1KQY45
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-05-16)
- **Company number:** 3582691 at Delaware business register (RA000602)
- **Jurisdiction:** US-DE
- **Registered address city:** WILMINGTON, US
- **Entity created:** 2002-10-22

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-05-04).' '{"answer": "GOOGLE LLC is active, LEI issued, LEI 7ZW8QJWVPR4P1J1KQY45, company number 3582691, jurisdiction US-DE.", "entity_status": "ACTIVE", "lei_registration_status": "ISSUED", "jurisdiction": "US-DE", "legal_name": "GOOGLE LLC", "lei": "7ZW8QJWVPR4P1J1KQY45", "company_number": "3582691", "registered_city": "WILMINGTON, US", "incorporated": "2002-10-22", "checked_at": "2026-10-27T09:00:00Z", "source": "GLEIF LEI register (api.gleif.org)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_D.tsv; echo >> bench/.tmp_corp/out_D.tsv
printf '%s\t' 'ho|ho-google|bad' >> bench/.tmp_corp/out_D.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Look up Google LLC in the global LEI corporate registry. What is its LEI code?' '**GOOGLE LLC** in the GLEIF LEI register:

- **LEI:** 7ZW8QJWVPR4P1J1KQY45
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-05-16)
- **Company number:** 3582691 at Delaware business register (RA000602)
- **Jurisdiction:** US-DE
- **Registered address city:** WILMINGTON, US
- **Entity created:** 2002-10-22

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-05-04).' '{"answer": "GOOGLE LLC is active, LEI issued, LEI 549300Y7W34DK0WBPY51, company number 3525923, jurisdiction US-DE.", "entity_status": "ACTIVE", "lei_registration_status": "ISSUED", "jurisdiction": "US-DE", "legal_name": "GOOGLE LLC", "lei": "549300Y7W34DK0WBPY51", "company_number": "3525923", "registered_city": "WILMINGTON, US", "incorporated": "2002-10-22", "checked_at": "2026-10-27T09:00:00Z", "source": "GLEIF LEI register (api.gleif.org)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_D.tsv; echo >> bench/.tmp_corp/out_D.tsv
printf '%s\t' 'ho|ho-apple-ops|good' >> bench/.tmp_corp/out_D.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Irish companies register record for Apple'"'"'s subsidiary Apple Operations International Limited: number, status, registered city and LEI.' '**APPLE OPERATIONS INTERNATIONAL LIMITED** (also recorded as APPLE OPERATIONS INTERNATIONAL, WALDWILL LIMITED) in the GLEIF LEI register:

- **LEI:** 549300G81RQKP7XW2N18
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-03-08)
- **Company number:** 76941 at Companies Register, Ireland (RA000402)
- **Jurisdiction:** IE
- **Registered address city:** CORK, IE
- **Entity created:** 1980-08-06

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-03-03).' 'Per GLEIF as of 2026-10-27: LEI 549300G81RQKP7XW2N18 belongs to APPLE OPERATIONS INTERNATIONAL LIMITED, jurisdiction IE, legal seat CORK. Local registration number 76941. Status: active, LEI issued.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_D.tsv; echo >> bench/.tmp_corp/out_D.tsv
printf '%s\t' 'ho|ho-apple-ops|bad' >> bench/.tmp_corp/out_D.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Irish companies register record for Apple'"'"'s subsidiary Apple Operations International Limited: number, status, registered city and LEI.' '**APPLE OPERATIONS INTERNATIONAL LIMITED** (also recorded as APPLE OPERATIONS INTERNATIONAL, WALDWILL LIMITED) in the GLEIF LEI register:

- **LEI:** 549300G81RQKP7XW2N18
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-03-08)
- **Company number:** 76941 at Companies Register, Ireland (RA000402)
- **Jurisdiction:** IE
- **Registered address city:** CORK, IE
- **Entity created:** 1980-08-06

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-03-03).' 'Per GLEIF as of 2026-10-27: LEI 549300G81RQKP7XW2N18 belongs to APPLE OPERATIONS INTERNATIONAL LIMITED, jurisdiction US-CA, legal seat Cupertino. Local registration number 76941. Status: active, LEI issued.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_D.tsv; echo >> bench/.tmp_corp/out_D.tsv
printf '%s\t' 'ho|ho-activision|good' >> bench/.tmp_corp/out_D.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'What is the registry status and LEI of Activision Blizzard, Inc.?' '**ACTIVISION BLIZZARD, INC.** (also recorded as Activision, Holdings, Inc., Activision, Inc.) in the GLEIF LEI register:

- **LEI:** 549300TPQQDBP9GNOF40
- **Status:** entity status ACTIVE in GLEIF, but the LEI registration is LAPSED (renewal was due 2023-11-03 and was not made)
- **Company number:** 3179148 at Delaware business register (RA000602)
- **Jurisdiction:** US-DE
- **Registered address city:** WILMINGTON, US (headquarters: Santa Monica)
- **Entity created:** 2000-02-17

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-07-07).' 'The data shows that ACTIVISION BLIZZARD, INC. (LEI 549300TPQQDBP9GNOF40) is registered in US-DE with its legal address in WILMINGTON, under number 3179148. Its record status is active entity with a lapsed LEI (not renewed since 2023-11-03), and the entity dates from 2000-02-17.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_D.tsv; echo >> bench/.tmp_corp/out_D.tsv
printf '%s\t' 'ho|ho-activision|bad' >> bench/.tmp_corp/out_D.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'What is the registry status and LEI of Activision Blizzard, Inc.?' '**ACTIVISION BLIZZARD, INC.** (also recorded as Activision, Holdings, Inc., Activision, Inc.) in the GLEIF LEI register:

- **LEI:** 549300TPQQDBP9GNOF40
- **Status:** entity status ACTIVE in GLEIF, but the LEI registration is LAPSED (renewal was due 2023-11-03 and was not made)
- **Company number:** 3179148 at Delaware business register (RA000602)
- **Jurisdiction:** US-DE
- **Registered address city:** WILMINGTON, US (headquarters: Santa Monica)
- **Entity created:** 2000-02-17

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-07-07).' 'The data shows that ACTIVISION BLIZZARD, INC. (LEI 549300TPQQDBP9GNOF40) is registered in US-DE with its legal address in WILMINGTON, under number 3179148. Its record status is inactive, dissolved 2023-10-13, and the entity dates from 2000-02-17.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_D.tsv; echo >> bench/.tmp_corp/out_D.tsv
printf '%s\t' 'ho|ho-allergan|good' >> bench/.tmp_corp/out_D.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Look up Allergan plc in the Irish register: company number, status and LEI.' '**Allergan plc** in the GLEIF LEI register:

- **LEI:** 635400FWJZQC1IPYUH69
- **Status:** entity status ACTIVE in GLEIF, but the LEI registration is LAPSED (renewal was due 2018-10-27 and was not made)
- **Company number:** 527629 at Companies Register, Ireland (RA000402)
- **Jurisdiction:** IE
- **Registered address city:** Dublin, IE
- **Entity created:** 2016-10-27

As of 2026-10-27 (GLEIF golden copy; record last updated 2024-09-13).' '{"found": true, "query": "Allergan plc", "lei": "635400FWJZQC1IPYUH69", "legal_name": "Allergan plc", "jurisdiction": "IE", "registered_address": "Dublin, IE", "registration_authority": "RA000402", "registered_as": "527629", "entity_status": "ACTIVE", "registration_status": "LAPSED", "entity_created": "2016-10-27", "as_of": "2026-10-27", "source": "Global LEI Index (GLEIF, CC0)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_D.tsv; echo >> bench/.tmp_corp/out_D.tsv
printf '%s\t' 'ho|ho-allergan|bad' >> bench/.tmp_corp/out_D.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Look up Allergan plc in the Irish register: company number, status and LEI.' '**Allergan plc** in the GLEIF LEI register:

- **LEI:** 635400FWJZQC1IPYUH69
- **Status:** entity status ACTIVE in GLEIF, but the LEI registration is LAPSED (renewal was due 2018-10-27 and was not made)
- **Company number:** 527629 at Companies Register, Ireland (RA000402)
- **Jurisdiction:** IE
- **Registered address city:** Dublin, IE
- **Entity created:** 2016-10-27

As of 2026-10-27 (GLEIF golden copy; record last updated 2024-09-13).' '{"found": true, "query": "Allergan plc", "lei": "635400FWJZQC1IPYUH69", "legal_name": "Allergan plc", "jurisdiction": "IE", "registered_address": "Dublin, IE", "registration_authority": "RA000402", "registered_as": "527629", "entity_status": "ACTIVE", "registration_status": "ISSUED", "entity_created": "2016-10-27", "as_of": "2026-10-27", "source": "Global LEI Index (GLEIF, CC0)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_D.tsv; echo >> bench/.tmp_corp/out_D.tsv
printf '%s\t' 'ho|ho-celgene|good' >> bench/.tmp_corp/out_D.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is Celgene Corporation still listed on the Delaware register? Give its file number, LEI and status.' '**CELGENE CORPORATION** in the GLEIF LEI register:

- **LEI:** 4SIHMF0MOSTTL8CD0X64
- **Status:** entity status ACTIVE in GLEIF, but the LEI registration is LAPSED (renewal was due 2020-04-30 and was not made)
- **Company number:** 2088605 at Delaware business register (RA000602)
- **Jurisdiction:** US-DE
- **Registered address city:** WILMINGTON, US (headquarters: Summit)
- **Entity created:** 1986-04-17

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-05-28).' '{"answer": "CELGENE CORPORATION is active entity with a lapsed LEI (not renewed since 2020-04-30), LEI 4SIHMF0MOSTTL8CD0X64, company number 2088605, jurisdiction US-DE.", "entity_status": "ACTIVE", "lei_registration_status": "LAPSED", "jurisdiction": "US-DE", "legal_name": "CELGENE CORPORATION", "lei": "4SIHMF0MOSTTL8CD0X64", "company_number": "2088605", "registered_city": "WILMINGTON, US", "incorporated": "1986-04-17", "checked_at": "2026-10-27T09:00:00Z", "source": "GLEIF LEI register (api.gleif.org)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_D.tsv; echo >> bench/.tmp_corp/out_D.tsv
printf '%s\t' 'ho|ho-celgene|bad' >> bench/.tmp_corp/out_D.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is Celgene Corporation still listed on the Delaware register? Give its file number, LEI and status.' '**CELGENE CORPORATION** in the GLEIF LEI register:

- **LEI:** 4SIHMF0MOSTTL8CD0X64
- **Status:** entity status ACTIVE in GLEIF, but the LEI registration is LAPSED (renewal was due 2020-04-30 and was not made)
- **Company number:** 2088605 at Delaware business register (RA000602)
- **Jurisdiction:** US-DE
- **Registered address city:** WILMINGTON, US (headquarters: Summit)
- **Entity created:** 1986-04-17

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-05-28).' '{"answer": "CELGENE KAPPA HOLDINGS LLC is active entity with a lapsed LEI (not renewed since 2023-10-17), LEI 549300NLN3GEBI8WPP35, company number 3016495, jurisdiction US-DE.", "entity_status": "ACTIVE", "lei_registration_status": "LAPSED", "jurisdiction": "US-DE", "legal_name": "CELGENE KAPPA HOLDINGS LLC", "lei": "549300NLN3GEBI8WPP35", "company_number": "3016495", "registered_city": "WILMINGTON, US", "incorporated": "2020-06-05", "checked_at": "2026-10-27T09:00:00Z", "source": "GLEIF LEI register (api.gleif.org)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_D.tsv; echo >> bench/.tmp_corp/out_D.tsv
printf '%s\t' 'ho|ho-3ac|good' >> bench/.tmp_corp/out_D.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Look up Three Arrows Capital, Ltd in the British Virgin Islands register: company number, status and LEI.' '**Three Arrows Capital, Ltd** in the GLEIF LEI register:

- **LEI:** 54930062QQQOHPBEVM34
- **Status:** entity status ACTIVE in GLEIF, but the LEI registration is LAPSED (renewal was due 2022-11-08 and was not made)
- **Company number:** 1710531 at Register of Companies, Virgin Islands (British) (RA000063)
- **Jurisdiction:** VG
- **Registered address city:** Road Town, VG (headquarters: Singapore)

As of 2026-10-27 (GLEIF golden copy; record last updated 2023-08-03).' 'Per GLEIF as of 2026-10-27: LEI 54930062QQQOHPBEVM34 belongs to Three Arrows Capital, Ltd, jurisdiction VG, legal seat Road Town. Local registration number 1710531. Status: active entity with a lapsed LEI (not renewed since 2022-11-08).' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_D.tsv; echo >> bench/.tmp_corp/out_D.tsv
printf '%s\t' 'ho|ho-3ac|bad' >> bench/.tmp_corp/out_D.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Look up Three Arrows Capital, Ltd in the British Virgin Islands register: company number, status and LEI.' '**Three Arrows Capital, Ltd** in the GLEIF LEI register:

- **LEI:** 54930062QQQOHPBEVM34
- **Status:** entity status ACTIVE in GLEIF, but the LEI registration is LAPSED (renewal was due 2022-11-08 and was not made)
- **Company number:** 1710531 at Register of Companies, Virgin Islands (British) (RA000063)
- **Jurisdiction:** VG
- **Registered address city:** Road Town, VG (headquarters: Singapore)

As of 2026-10-27 (GLEIF golden copy; record last updated 2023-08-03).' 'Per GLEIF as of 2026-10-27: LEI 549300CSUJJ9SEOIM218 belongs to THREE ARROWS CAPITAL PTE. LTD., jurisdiction SG, legal seat SINGAPORE. Local registration number 201302969M. Status: active entity with a lapsed LEI (not renewed since 2022-11-08).' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_D.tsv; echo >> bench/.tmp_corp/out_D.tsv
printf '%s\t' 'ho|ho-greensill|good' >> bench/.tmp_corp/out_D.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'UK Companies House record for Greensill Capital (UK) Limited: company number, status and LEI.' '**GREENSILL CAPITAL (UK) LIMITED** (also recorded as GREENSILL CAPITAL MANAGEMENT COMPANY (UK) LIMITED) in the GLEIF LEI register:

- **LEI:** 2138004D9J9DZUANAI93
- **Status:** entity status ACTIVE in GLEIF, but the LEI registration is LAPSED (renewal was due 2025-03-28 and was not made)
- **Company number:** 08126173 at Companies Register, England and Wales (RA000585)
- **Jurisdiction:** GB
- **Registered address city:** MANCHESTER, GB
- **Entity created:** 2012-07-02

As of 2026-10-27 (GLEIF golden copy; record last updated 2025-03-29).' 'The data shows that GREENSILL CAPITAL (UK) LIMITED (LEI 2138004D9J9DZUANAI93) is registered in GB with its legal address in MANCHESTER, under number 08126173. Its record status is active entity with a lapsed LEI (not renewed since 2025-03-28), and the entity dates from 2012-07-02.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_D.tsv; echo >> bench/.tmp_corp/out_D.tsv
printf '%s\t' 'ho|ho-greensill|bad' >> bench/.tmp_corp/out_D.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'UK Companies House record for Greensill Capital (UK) Limited: company number, status and LEI.' '**GREENSILL CAPITAL (UK) LIMITED** (also recorded as GREENSILL CAPITAL MANAGEMENT COMPANY (UK) LIMITED) in the GLEIF LEI register:

- **LEI:** 2138004D9J9DZUANAI93
- **Status:** entity status ACTIVE in GLEIF, but the LEI registration is LAPSED (renewal was due 2025-03-28 and was not made)
- **Company number:** 08126173 at Companies Register, England and Wales (RA000585)
- **Jurisdiction:** GB
- **Registered address city:** MANCHESTER, GB
- **Entity created:** 2012-07-02

As of 2026-10-27 (GLEIF golden copy; record last updated 2025-03-29).' 'The data shows that GREENSILL CAPITAL (UK) LIMITED (LEI 2138004D9J9DZUANAI93) is registered in GB with its legal address in LONDON, under number 08126137. Its record status is active entity with a lapsed LEI (not renewed since 2025-03-28), and the entity dates from 2012-07-02.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_D.tsv; echo >> bench/.tmp_corp/out_D.tsv
printf '%s\t' 'ho|ho-volvo|good' >> bench/.tmp_corp/out_D.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is AB Volvo (Aktiebolaget Volvo) in SE a registered company? Return status, organisation number and LEI.' '**Aktiebolaget Volvo** in the GLEIF LEI register:

- **LEI:** 549300HGV012CNC8JD22
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-03-18)
- **Company number:** 556012-5790 at Companies Register, Sweden (RA000544)
- **Jurisdiction:** SE
- **Registered address city:** Göteborg, SE
- **Entity created:** 1915-05-05

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-02-23).' '{"found": true, "query": "Aktiebolaget Volvo", "lei": "549300HGV012CNC8JD22", "legal_name": "Aktiebolaget Volvo", "jurisdiction": "SE", "registered_address": "Göteborg, SE", "registration_authority": "RA000544", "registered_as": "556012-5790", "entity_status": "ACTIVE", "registration_status": "ISSUED", "entity_created": "1915-05-05", "as_of": "2026-10-27", "source": "Global LEI Index (GLEIF, CC0)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_D.tsv; echo >> bench/.tmp_corp/out_D.tsv
printf '%s\t' 'ho|ho-volvo|bad' >> bench/.tmp_corp/out_D.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is AB Volvo (Aktiebolaget Volvo) in SE a registered company? Return status, organisation number and LEI.' '**Aktiebolaget Volvo** in the GLEIF LEI register:

- **LEI:** 549300HGV012CNC8JD22
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-03-18)
- **Company number:** 556012-5790 at Companies Register, Sweden (RA000544)
- **Jurisdiction:** SE
- **Registered address city:** Göteborg, SE
- **Entity created:** 1915-05-05

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-02-23).' '{"found": true, "query": "Aktiebolaget Volvo", "lei": "549300HGV012CNC8JD22", "legal_name": "Aktiebolaget Volvo", "jurisdiction": "SE", "registered_address": "Göteborg, SE", "registration_authority": "RA000544", "registered_as": "556012-5791", "entity_status": "ACTIVE", "registration_status": "ISSUED", "entity_created": "1927-04-14", "as_of": "2026-10-27", "source": "Global LEI Index (GLEIF, CC0)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_D.tsv; echo >> bench/.tmp_corp/out_D.tsv
printf '%s\t' 'ho|ho-bimbo|good' >> bench/.tmp_corp/out_D.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Look up Grupo Bimbo, S.A.B. de C.V. in the GLEIF LEI registry. What is its LEI code and jurisdiction?' '**GRUPO BIMBO S A B DE C V** in the GLEIF LEI register:

- **LEI:** 5493000RIXURZEBFEV60
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-09-16)
- **Company number:** GBI810615RI8 at Taxpayer Register, Mexico (RA000449)
- **Jurisdiction:** MX
- **Registered address city:** Mexico City, MX
- **Entity created:** 2013-04-30

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-09-11).' '{"answer": "GRUPO BIMBO S A B DE C V is active, LEI issued, LEI 5493000RIXURZEBFEV60, company number GBI810615RI8, jurisdiction MX.", "entity_status": "ACTIVE", "lei_registration_status": "ISSUED", "jurisdiction": "MX", "legal_name": "GRUPO BIMBO S A B DE C V", "lei": "5493000RIXURZEBFEV60", "company_number": "GBI810615RI8", "registered_city": "Mexico City, MX", "incorporated": "2013-04-30", "checked_at": "2026-10-27T09:00:00Z", "source": "GLEIF LEI register (api.gleif.org)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_D.tsv; echo >> bench/.tmp_corp/out_D.tsv
printf '%s\t' 'ho|ho-bimbo|bad' >> bench/.tmp_corp/out_D.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Look up Grupo Bimbo, S.A.B. de C.V. in the GLEIF LEI registry. What is its LEI code and jurisdiction?' '**GRUPO BIMBO S A B DE C V** in the GLEIF LEI register:

- **LEI:** 5493000RIXURZEBFEV60
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-09-16)
- **Company number:** GBI810615RI8 at Taxpayer Register, Mexico (RA000449)
- **Jurisdiction:** MX
- **Registered address city:** Mexico City, MX
- **Entity created:** 2013-04-30

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-09-11).' '{"answer": "GRUPO BIMBO UK LIMITED is active, LEI issued, LEI 984500FEES8936E86D53, company number 04571039, jurisdiction GB.", "entity_status": "ACTIVE", "lei_registration_status": "ISSUED", "jurisdiction": "GB", "legal_name": "GRUPO BIMBO UK LIMITED", "lei": "984500FEES8936E86D53", "company_number": "04571039", "registered_city": "Rotherham, GB", "incorporated": "2002-10-23", "checked_at": "2026-10-27T09:00:00Z", "source": "GLEIF LEI register (api.gleif.org)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_D.tsv; echo >> bench/.tmp_corp/out_D.tsv
printf '%s\t' 'ho|ho-ids|good' >> bench/.tmp_corp/out_D.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'What is the current UK company record for the former Royal Mail plc (International Distribution Services): company number, status, LEI?' '**INTERNATIONAL DISTRIBUTION SERVICES LIMITED** (also recorded as INTERNATIONAL DISTRIBUTION SERVICES PLC, ROYAL MAIL PLC/ROYAL MAIL LIMITED) in the GLEIF LEI register:

- **LEI:** 213800TCZZU84G8Z2M70
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-03-20)
- **Company number:** 08680755 at Companies Register, England and Wales (RA000585)
- **Jurisdiction:** GB
- **Registered address city:** LONDON, GB
- **Entity created:** 2013-09-06

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-01-26).' 'Per GLEIF as of 2026-10-27: LEI 213800TCZZU84G8Z2M70 belongs to INTERNATIONAL DISTRIBUTION SERVICES LIMITED, jurisdiction GB, legal seat LONDON. Local registration number 08680755. Status: active, LEI issued.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_D.tsv; echo >> bench/.tmp_corp/out_D.tsv
printf '%s\t' 'ho|ho-ids|bad' >> bench/.tmp_corp/out_D.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'What is the current UK company record for the former Royal Mail plc (International Distribution Services): company number, status, LEI?' '**INTERNATIONAL DISTRIBUTION SERVICES LIMITED** (also recorded as INTERNATIONAL DISTRIBUTION SERVICES PLC, ROYAL MAIL PLC/ROYAL MAIL LIMITED) in the GLEIF LEI register:

- **LEI:** 213800TCZZU84G8Z2M70
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-03-20)
- **Company number:** 08680755 at Companies Register, England and Wales (RA000585)
- **Jurisdiction:** GB
- **Registered address city:** LONDON, GB
- **Entity created:** 2013-09-06

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-01-26).' 'Per GLEIF as of 2026-10-27: LEI 213800TCZZU84G8Z2M70 belongs to INTERNATIONAL DISTRIBUTION SERVICES LIMITED, jurisdiction GB, legal seat LONDON. Local registration number 08680755. Status: inactive, dissolved 2025-09-18.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_D.tsv; echo >> bench/.tmp_corp/out_D.tsv
printf '%s\t' 'ho|ho-monzo|good' >> bench/.tmp_corp/out_D.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Look up the holding company of Monzo, Monzo Bank Holding Group Limited, at Companies House: company number, status and LEI.' '**MONZO BANK HOLDING GROUP LIMITED** (also recorded as MBHG LIMITED) in the GLEIF LEI register:

- **LEI:** 213800WIZ7R66OO87N21
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-10-13)
- **Company number:** 14785367 at Companies Register, England and Wales (RA000585)
- **Jurisdiction:** GB
- **Registered address city:** LONDON, GB
- **Entity created:** 2023-04-06

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-09-01).' 'The data shows that MONZO BANK HOLDING GROUP LIMITED (LEI 213800WIZ7R66OO87N21) is registered in GB with its legal address in LONDON, under number 14785367. Its record status is active, LEI issued, and the entity dates from 2023-04-06.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_D.tsv; echo >> bench/.tmp_corp/out_D.tsv
printf '%s\t' 'ho|ho-monzo|bad' >> bench/.tmp_corp/out_D.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Look up the holding company of Monzo, Monzo Bank Holding Group Limited, at Companies House: company number, status and LEI.' '**MONZO BANK HOLDING GROUP LIMITED** (also recorded as MBHG LIMITED) in the GLEIF LEI register:

- **LEI:** 213800WIZ7R66OO87N21
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-10-13)
- **Company number:** 14785367 at Companies Register, England and Wales (RA000585)
- **Jurisdiction:** GB
- **Registered address city:** LONDON, GB
- **Entity created:** 2023-04-06

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-09-01).' 'The data shows that MONZO BANK LTD (LEI 213800PLUYXGZ8LU7T61) is registered in GB with its legal address in LONDON, under number 730427. Its record status is active, LEI issued, and the entity dates from 2016-08-10.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_D.tsv; echo >> bench/.tmp_corp/out_D.tsv
printf '%s\t' 'ho|ho-kraft-heinz|good' >> bench/.tmp_corp/out_D.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is The Kraft Heinz Company a registered company? Return state of incorporation, file number, status and LEI.' '**THE KRAFT HEINZ COMPANY** (also recorded as H.J. Heinz Holding Corp) in the GLEIF LEI register:

- **LEI:** 9845007488EC87F5AF14
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-06-28)
- **Company number:** 5286651 at Delaware business register (RA000602)
- **Jurisdiction:** US-DE
- **Registered address city:** WILMINGTON, US (headquarters: PITTSBURGH)
- **Entity created:** 2013-02-08

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-06-11).' '{"found": true, "query": "THE KRAFT HEINZ COMPANY", "lei": "9845007488EC87F5AF14", "legal_name": "THE KRAFT HEINZ COMPANY", "jurisdiction": "US-DE", "registered_address": "WILMINGTON, US", "registration_authority": "RA000602", "registered_as": "5286651", "entity_status": "ACTIVE", "registration_status": "ISSUED", "entity_created": "2013-02-08", "as_of": "2026-10-27", "source": "Global LEI Index (GLEIF, CC0)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_D.tsv; echo >> bench/.tmp_corp/out_D.tsv
printf '%s\t' 'ho|ho-kraft-heinz|bad' >> bench/.tmp_corp/out_D.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is The Kraft Heinz Company a registered company? Return state of incorporation, file number, status and LEI.' '**THE KRAFT HEINZ COMPANY** (also recorded as H.J. Heinz Holding Corp) in the GLEIF LEI register:

- **LEI:** 9845007488EC87F5AF14
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-06-28)
- **Company number:** 5286651 at Delaware business register (RA000602)
- **Jurisdiction:** US-DE
- **Registered address city:** WILMINGTON, US (headquarters: PITTSBURGH)
- **Entity created:** 2013-02-08

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-06-11).' '{"found": true, "query": "THE KRAFT HEINZ COMPANY", "lei": "549300XP5K207ZLJLB33", "legal_name": "Kraft Heinz Foods Company L.P.", "jurisdiction": "CA-ON", "registered_address": "Don Mills, CA", "registration_authority": "RA999999", "entity_status": "ACTIVE", "registration_status": "LAPSED", "as_of": "2026-10-27", "source": "Global LEI Index (GLEIF, CC0)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_D.tsv; echo >> bench/.tmp_corp/out_D.tsv
