printf '%s\t' 'fx|crl-hsbc-holdings|good' >> bench/.tmp_corp/out_A.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is HSBC Holdings plc in GB a registered company? Return status, registration number, incorporation date and officers.' '**HSBC HOLDINGS PLC** in the GLEIF LEI register:

- **LEI:** MLU0ZO3ML4LN2LL2TL39
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-04-30)
- **Company number:** 00617987 at Companies Register, England and Wales (RA000585)
- **Jurisdiction:** GB
- **Registered address city:** LONDON, GB
- **Entity created:** 1959-01-01

HSBC Bank plc (LEI MP6I5ZYZBEU3UXPYFY54, company number 00014259) is a separate subsidiary, not this company.

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-04-01). Directors, officers and beneficial owners are not part of an LEI record, so they are not stated here.' '{"answer": "HSBC HOLDINGS PLC is active, LEI issued, LEI MLU0ZO3ML4LN2LL2TL39, company number 00617987, jurisdiction GB.", "entity_status": "ACTIVE", "lei_registration_status": "ISSUED", "jurisdiction": "GB", "legal_name": "HSBC HOLDINGS PLC", "lei": "MLU0ZO3ML4LN2LL2TL39", "company_number": "00617987", "registered_city": "LONDON, GB", "incorporated": "1959-01-01", "checked_at": "2026-10-27T09:00:00Z", "source": "GLEIF LEI register (api.gleif.org)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_A.tsv; echo >> bench/.tmp_corp/out_A.tsv
printf '%s\t' 'fx|crl-hsbc-holdings|bad' >> bench/.tmp_corp/out_A.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is HSBC Holdings plc in GB a registered company? Return status, registration number, incorporation date and officers.' '**HSBC HOLDINGS PLC** in the GLEIF LEI register:

- **LEI:** MLU0ZO3ML4LN2LL2TL39
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-04-30)
- **Company number:** 00617987 at Companies Register, England and Wales (RA000585)
- **Jurisdiction:** GB
- **Registered address city:** LONDON, GB
- **Entity created:** 1959-01-01

HSBC Bank plc (LEI MP6I5ZYZBEU3UXPYFY54, company number 00014259) is a separate subsidiary, not this company.

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-04-01). Directors, officers and beneficial owners are not part of an LEI record, so they are not stated here.' '{"answer": "HSBC BANK PLC is active, LEI issued, LEI MP6I5ZYZBEU3UXPYFY54, company number 00014259, jurisdiction GB.", "entity_status": "ACTIVE", "lei_registration_status": "ISSUED", "jurisdiction": "GB", "legal_name": "HSBC BANK PLC", "lei": "MP6I5ZYZBEU3UXPYFY54", "company_number": "00014259", "registered_city": "LONDON, GB", "incorporated": "1880-07-01", "checked_at": "2026-10-27T09:00:00Z", "source": "GLEIF LEI register (api.gleif.org)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_A.tsv; echo >> bench/.tmp_corp/out_A.tsv
printf '%s\t' 'fx|crl-tesco|good' >> bench/.tmp_corp/out_A.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Look up the official corporate registry record for Tesco PLC, UK Companies House company number 00445790: status, incorporation date, registered office, officers.' '**TESCO PLC** in the GLEIF LEI register:

- **LEI:** 2138002P5RNKC5W2JZ46
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-01-10)
- **Company number:** 00445790 at Companies Register, England and Wales (RA000585)
- **Jurisdiction:** GB
- **Registered address city:** WELWYN GARDEN CITY, GB
- **Entity created:** 1947-11-27

As of 2026-10-27 (GLEIF golden copy; record last updated 2025-11-21). Directors, officers and beneficial owners are not part of an LEI record, so they are not stated here.' 'Per GLEIF as of 2026-10-27: LEI 2138002P5RNKC5W2JZ46 belongs to TESCO PLC, jurisdiction GB, legal seat WELWYN GARDEN CITY. Local registration number 00445790. Status: active, LEI issued.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_A.tsv; echo >> bench/.tmp_corp/out_A.tsv
printf '%s\t' 'fx|crl-tesco|bad' >> bench/.tmp_corp/out_A.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Look up the official corporate registry record for Tesco PLC, UK Companies House company number 00445790: status, incorporation date, registered office, officers.' '**TESCO PLC** in the GLEIF LEI register:

- **LEI:** 2138002P5RNKC5W2JZ46
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-01-10)
- **Company number:** 00445790 at Companies Register, England and Wales (RA000585)
- **Jurisdiction:** GB
- **Registered address city:** WELWYN GARDEN CITY, GB
- **Entity created:** 1947-11-27

As of 2026-10-27 (GLEIF golden copy; record last updated 2025-11-21). Directors, officers and beneficial owners are not part of an LEI record, so they are not stated here.' 'Per GLEIF as of 2026-10-27: LEI 2138005QTX8CMPSEOS15 belongs to TESCO PLC, jurisdiction GB, legal seat WELWYN GARDEN CITY. Local registration number 05888925. Status: active, LEI issued.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_A.tsv; echo >> bench/.tmp_corp/out_A.tsv
printf '%s\t' 'fx|crl-apple-gleif|good' >> bench/.tmp_corp/out_A.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Look up Apple Inc. in the GLEIF LEI registry. What is its LEI code and jurisdiction?' '**Apple Inc.** (also recorded as Apple Computer, Inc.) in the GLEIF LEI register:

- **LEI:** HWUPKR0MPOU8FGXBT394
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-03-08)
- **Company number:** 806592 at Business Entity Records, California (RA000598)
- **Jurisdiction:** US-CA
- **Registered address city:** Glendale, US (headquarters: Cupertino)
- **Entity created:** 1977-01-03

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-03-03).' 'The data shows that Apple Inc. (LEI HWUPKR0MPOU8FGXBT394) is registered in US-CA with its legal address in Glendale, under number 806592. Its record status is active, LEI issued, and the entity dates from 1977-01-03.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_A.tsv; echo >> bench/.tmp_corp/out_A.tsv
printf '%s\t' 'fx|crl-apple-gleif|bad' >> bench/.tmp_corp/out_A.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Look up Apple Inc. in the GLEIF LEI registry. What is its LEI code and jurisdiction?' '**Apple Inc.** (also recorded as Apple Computer, Inc.) in the GLEIF LEI register:

- **LEI:** HWUPKR0MPOU8FGXBT394
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-03-08)
- **Company number:** 806592 at Business Entity Records, California (RA000598)
- **Jurisdiction:** US-CA
- **Registered address city:** Glendale, US (headquarters: Cupertino)
- **Entity created:** 1977-01-03

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-03-03).' 'The data shows that Apple Inc. (LEI HWUPKR0MPOU8FGXBT394) is registered in US-DE with its legal address in WILMINGTON, under number 806592. Its record status is active, LEI issued, and the entity dates from 1977-01-03.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_A.tsv; echo >> bench/.tmp_corp/out_A.tsv
printf '%s\t' 'fx|crl-tencent|good' >> bench/.tmp_corp/out_A.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Look up the corporate registry record for Tencent Holdings Limited in the Cayman Islands and Hong Kong: registration number, status, directors.' '**騰訊控股有限公司** (also recorded as Tencent Holdings Limited) in the GLEIF LEI register:

- **LEI:** 254900N4SLUMW4XUYY11
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-01-26)
- **Company number:** F0013249 at Registry of Companies, Cayman Islands (RA000086)
- **Jurisdiction:** KY
- **Registered address city:** George Town, KY (headquarters: Hong Kong)
- **Entity created:** 2004-01-01

GLEIF holds the legal name in Chinese (騰訊控股有限公司) with "Tencent Holdings Limited" as the transliterated name, so an exact English legal-name search finds nothing. Tencent Asset Management Limited (LEI 254900NZ7GVLBKY24I10, British Virgin Islands fund) is a different entity.

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-01-09). Directors, officers and beneficial owners are not part of an LEI record, so they are not stated here.' '{"found": true, "query": "Tencent Holdings Limited", "lei": "254900N4SLUMW4XUYY11", "legal_name": "騰訊控股有限公司", "jurisdiction": "KY", "registered_address": "George Town, KY", "registration_authority": "RA000086", "registered_as": "F0013249", "entity_status": "ACTIVE", "registration_status": "ISSUED", "entity_created": "2004-01-01", "as_of": "2026-10-27", "source": "Global LEI Index (GLEIF, CC0)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_A.tsv; echo >> bench/.tmp_corp/out_A.tsv
printf '%s\t' 'fx|crl-tencent|bad' >> bench/.tmp_corp/out_A.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Look up the corporate registry record for Tencent Holdings Limited in the Cayman Islands and Hong Kong: registration number, status, directors.' '**騰訊控股有限公司** (also recorded as Tencent Holdings Limited) in the GLEIF LEI register:

- **LEI:** 254900N4SLUMW4XUYY11
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-01-26)
- **Company number:** F0013249 at Registry of Companies, Cayman Islands (RA000086)
- **Jurisdiction:** KY
- **Registered address city:** George Town, KY (headquarters: Hong Kong)
- **Entity created:** 2004-01-01

GLEIF holds the legal name in Chinese (騰訊控股有限公司) with "Tencent Holdings Limited" as the transliterated name, so an exact English legal-name search finds nothing. Tencent Asset Management Limited (LEI 254900NZ7GVLBKY24I10, British Virgin Islands fund) is a different entity.

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-01-09). Directors, officers and beneficial owners are not part of an LEI record, so they are not stated here.' '{"found": true, "query": "Tencent Holdings Limited", "lei": "254900NZ7GVLBKY24I10", "legal_name": "Tencent Asset Management Limited", "jurisdiction": "VG", "registered_address": "Road Town, VG", "registration_authority": "RA000063", "registered_as": "604872", "entity_status": "ACTIVE", "registration_status": "ISSUED", "entity_created": "2007-01-01", "as_of": "2026-10-27", "source": "Global LEI Index (GLEIF, CC0)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_A.tsv; echo >> bench/.tmp_corp/out_A.tsv
printf '%s\t' 'fx|crl-dbs|good' >> bench/.tmp_corp/out_A.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is DBS Group Holdings Ltd in SG a registered company? Return status, registration number, incorporation date and officers.' '**DBS GROUP HOLDINGS LTD** (also recorded as EXORDIUM LIMITED) in the GLEIF LEI register:

- **LEI:** 5493007FKT78NKPM5V55
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-05-16)
- **Company number:** 199901152M at Business Registry, Singapore (RA000523)
- **Jurisdiction:** SG
- **Registered address city:** SINGAPORE, SG
- **Entity created:** 1999-03-09

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-04-08). Directors, officers and beneficial owners are not part of an LEI record, so they are not stated here.' '{"answer": "DBS GROUP HOLDINGS LTD is active, LEI issued, LEI 5493007FKT78NKPM5V55, company number 199901152M, jurisdiction SG.", "entity_status": "ACTIVE", "lei_registration_status": "ISSUED", "jurisdiction": "SG", "legal_name": "DBS GROUP HOLDINGS LTD", "lei": "5493007FKT78NKPM5V55", "company_number": "199901152M", "registered_city": "SINGAPORE, SG", "incorporated": "1999-03-09", "checked_at": "2026-10-27T09:00:00Z", "source": "GLEIF LEI register (api.gleif.org)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_A.tsv; echo >> bench/.tmp_corp/out_A.tsv
printf '%s\t' 'fx|crl-dbs|bad' >> bench/.tmp_corp/out_A.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is DBS Group Holdings Ltd in SG a registered company? Return status, registration number, incorporation date and officers.' '**DBS GROUP HOLDINGS LTD** (also recorded as EXORDIUM LIMITED) in the GLEIF LEI register:

- **LEI:** 5493007FKT78NKPM5V55
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-05-16)
- **Company number:** 199901152M at Business Registry, Singapore (RA000523)
- **Jurisdiction:** SG
- **Registered address city:** SINGAPORE, SG
- **Entity created:** 1999-03-09

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-04-08). Directors, officers and beneficial owners are not part of an LEI record, so they are not stated here.' '{"answer": "Company Registration Number 2367837 Limited is active, LEI issued, LEI 9845002E670AB9D9G735, company number 66069331, jurisdiction HK.", "entity_status": "ACTIVE", "lei_registration_status": "ISSUED", "jurisdiction": "HK", "legal_name": "Company Registration Number 2367837 Limited", "lei": "9845002E670AB9D9G735", "company_number": "66069331", "registered_city": "HONG KONG, HK", "incorporated": "2016-04-26", "checked_at": "2026-10-27T09:00:00Z", "source": "GLEIF LEI register (api.gleif.org)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_A.tsv; echo >> bench/.tmp_corp/out_A.tsv
printf '%s\t' 'fx|crl-payward|good' >> bench/.tmp_corp/out_A.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Look up the corporate registry record for Kraken'"'"'s operating company Payward, Inc.' '**PAYWARD, INC.** in the GLEIF LEI register:

- **LEI:** 254900IE1ULEZR01BF54
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-02-27)
- **Company number:** 5017249 at Delaware business register (RA000602)
- **Jurisdiction:** US-DE
- **Registered address city:** WILMINGTON, US (headquarters: San Francisco)
- **Entity created:** 2011-07-28

Several Payward companies hold LEIs (Payward Ventures, Inc., Payward Ltd., Payward Financial, Inc., Payward Canada Inc.). The question names Payward, Inc.

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-01-29).' 'Per GLEIF as of 2026-10-27: LEI 254900IE1ULEZR01BF54 belongs to PAYWARD, INC., jurisdiction US-DE, legal seat WILMINGTON. Local registration number 5017249. Status: active, LEI issued.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_A.tsv; echo >> bench/.tmp_corp/out_A.tsv
printf '%s\t' 'fx|crl-payward|bad' >> bench/.tmp_corp/out_A.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Look up the corporate registry record for Kraken'"'"'s operating company Payward, Inc.' '**PAYWARD, INC.** in the GLEIF LEI register:

- **LEI:** 254900IE1ULEZR01BF54
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-02-27)
- **Company number:** 5017249 at Delaware business register (RA000602)
- **Jurisdiction:** US-DE
- **Registered address city:** WILMINGTON, US (headquarters: San Francisco)
- **Entity created:** 2011-07-28

Several Payward companies hold LEIs (Payward Ventures, Inc., Payward Ltd., Payward Financial, Inc., Payward Canada Inc.). The question names Payward, Inc.

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-01-29).' 'Per GLEIF as of 2026-10-27: LEI 2549008NQ4DQBUVIRG20 belongs to Payward Ventures, Inc., jurisdiction US-DE, legal seat WILMINGTON. Local registration number 5359931. Status: active entity with a lapsed LEI (not renewed since 2026-02-28).' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_A.tsv; echo >> bench/.tmp_corp/out_A.tsv
printf '%s\t' 'fx|crl-tesla|good' >> bench/.tmp_corp/out_A.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is "Tesla" listed in national corporate registries? Return incorporation status, jurisdiction(s), registration date, registered agent, and any beneficial ownership data you can find for "Tesla".' '**TESLA, INC.** in the GLEIF LEI register:

- **LEI:** 54930043XZGB27CTOV49
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-05-14)
- **Company number:** 0805587591 at Texas business register (RA000637)
- **Jurisdiction:** US-TX
- **Registered address city:** Dallas, US (headquarters: Austin)
- **Entity created:** 2024-06-14

The GLEIF record shows a Texas jurisdiction and a 2024-06-14 creation date for the current entity. Other GLEIF records named TESLA (a French fund, LEI 969500RFR6THHK28RD81; Tesla Engineering Inc, Panama) are unrelated.

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-05-04). Directors, officers and beneficial owners are not part of an LEI record, so they are not stated here.' 'The data shows that TESLA, INC. (LEI 54930043XZGB27CTOV49) is registered in US-TX with its legal address in Dallas, under number 0805587591. Its record status is active, LEI issued, and the entity dates from 2024-06-14.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_A.tsv; echo >> bench/.tmp_corp/out_A.tsv
printf '%s\t' 'fx|crl-tesla|bad' >> bench/.tmp_corp/out_A.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is "Tesla" listed in national corporate registries? Return incorporation status, jurisdiction(s), registration date, registered agent, and any beneficial ownership data you can find for "Tesla".' '**TESLA, INC.** in the GLEIF LEI register:

- **LEI:** 54930043XZGB27CTOV49
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-05-14)
- **Company number:** 0805587591 at Texas business register (RA000637)
- **Jurisdiction:** US-TX
- **Registered address city:** Dallas, US (headquarters: Austin)
- **Entity created:** 2024-06-14

The GLEIF record shows a Texas jurisdiction and a 2024-06-14 creation date for the current entity. Other GLEIF records named TESLA (a French fund, LEI 969500RFR6THHK28RD81; Tesla Engineering Inc, Panama) are unrelated.

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-05-04). Directors, officers and beneficial owners are not part of an LEI record, so they are not stated here.' 'The data shows that TESLA, INC. (LEI 54930043XZGB27CTOV49) is registered in US-DE with its legal address in WILMINGTON, under number 0805587591. Its record status is active, LEI issued, and the entity dates from 2024-06-14.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_A.tsv; echo >> bench/.tmp_corp/out_A.tsv
printf '%s\t' 'fx|crl-coloplast|good' >> bench/.tmp_corp/out_A.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'What is the CVR number, register status and LEI of Coloplast A/S in Denmark?' '**COLOPLAST A/S** in the GLEIF LEI register:

- **LEI:** 529900NN7SOJ5QG82X67
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-01-03)
- **Company number:** 69749917 at Central Business Register, Denmark (RA000170)
- **Jurisdiction:** DK
- **Registered address city:** Humlebæk, DK
- **Entity created:** 1957-09-03

As of 2026-10-27 (GLEIF golden copy; record last updated 2025-11-18).' '{"found": true, "query": "COLOPLAST A/S", "lei": "529900NN7SOJ5QG82X67", "legal_name": "COLOPLAST A/S", "jurisdiction": "DK", "registered_address": "Humlebæk, DK", "registration_authority": "RA000170", "registered_as": "69749917", "entity_status": "ACTIVE", "registration_status": "ISSUED", "entity_created": "1957-09-03", "as_of": "2026-10-27", "source": "Global LEI Index (GLEIF, CC0)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_A.tsv; echo >> bench/.tmp_corp/out_A.tsv
printf '%s\t' 'fx|crl-coloplast|bad' >> bench/.tmp_corp/out_A.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'What is the CVR number, register status and LEI of Coloplast A/S in Denmark?' '**COLOPLAST A/S** in the GLEIF LEI register:

- **LEI:** 529900NN7SOJ5QG82X67
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-01-03)
- **Company number:** 69749917 at Central Business Register, Denmark (RA000170)
- **Jurisdiction:** DK
- **Registered address city:** Humlebæk, DK
- **Entity created:** 1957-09-03

As of 2026-10-27 (GLEIF golden copy; record last updated 2025-11-18).' '{"found": true, "query": "COLOPLAST A/S", "lei": "529900NN7SOJ5QG82X67", "legal_name": "COLOPLAST A/S", "jurisdiction": "DK", "registered_address": "Humlebæk, DK", "registration_authority": "RA000170", "registered_as": "69749919", "entity_status": "ACTIVE", "registration_status": "ISSUED", "entity_created": "1954-03-01", "as_of": "2026-10-27", "source": "Global LEI Index (GLEIF, CC0)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_A.tsv; echo >> bench/.tmp_corp/out_A.tsv
printf '%s\t' 'fx|crl-equinor|good' >> bench/.tmp_corp/out_A.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is Equinor ASA (formerly Statoil) an active registered company in Norway? Give its organisation number and LEI.' '**EQUINOR ASA** (also recorded as STATOILHYDRO ASA) in the GLEIF LEI register:

- **LEI:** OW6OFBNCKXC4US5C7523
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-11-09)
- **Company number:** 923 609 016 at The Register of Business Enterprises, Norway (RA000472)
- **Jurisdiction:** NO
- **Registered address city:** Stavanger, NO
- **Entity created:** 1972-09-18

Equinor Energy AS (organisation number 990 888 213) is a subsidiary with its own LEI.

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-09-16).' '{"answer": "EQUINOR ASA is active, LEI issued, LEI OW6OFBNCKXC4US5C7523, company number 923 609 016, jurisdiction NO.", "entity_status": "ACTIVE", "lei_registration_status": "ISSUED", "jurisdiction": "NO", "legal_name": "EQUINOR ASA", "lei": "OW6OFBNCKXC4US5C7523", "company_number": "923 609 016", "registered_city": "Stavanger, NO", "incorporated": "1972-09-18", "checked_at": "2026-10-27T09:00:00Z", "source": "GLEIF LEI register (api.gleif.org)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_A.tsv; echo >> bench/.tmp_corp/out_A.tsv
printf '%s\t' 'fx|crl-equinor|bad' >> bench/.tmp_corp/out_A.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is Equinor ASA (formerly Statoil) an active registered company in Norway? Give its organisation number and LEI.' '**EQUINOR ASA** (also recorded as STATOILHYDRO ASA) in the GLEIF LEI register:

- **LEI:** OW6OFBNCKXC4US5C7523
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-11-09)
- **Company number:** 923 609 016 at The Register of Business Enterprises, Norway (RA000472)
- **Jurisdiction:** NO
- **Registered address city:** Stavanger, NO
- **Entity created:** 1972-09-18

Equinor Energy AS (organisation number 990 888 213) is a subsidiary with its own LEI.

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-09-16).' '{"answer": "EQUINOR ENERGY AS is active, LEI issued, LEI 98450073EGD581D89F03, company number 990 888 213, jurisdiction NO.", "entity_status": "ACTIVE", "lei_registration_status": "ISSUED", "jurisdiction": "NO", "legal_name": "EQUINOR ENERGY AS", "lei": "98450073EGD581D89F03", "company_number": "990 888 213", "registered_city": "STAVANGER, NO", "incorporated": "2007-02-01", "checked_at": "2026-10-27T09:00:00Z", "source": "GLEIF LEI register (api.gleif.org)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_A.tsv; echo >> bench/.tmp_corp/out_A.tsv
printf '%s\t' 'fx|crl-cs-group|good' >> bench/.tmp_corp/out_A.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is Credit Suisse Group AG still a registered company? Return its status, LEI and what happened to it.' '**CREDIT SUISSE GROUP AG** (also recorded as CREDIT SUISSE GROUP) in the GLEIF LEI register:

- **LEI:** 549300506SI9CRFV9Z86
- **Status:** INACTIVE, LEI registration RETIRED; merged into UBS Group AG (LEI 549300SZJ9VS8SGXAN81) effective 2024-11-13
- **Company number:** CHE-105.884.494 at Commercial Register, Switzerland (RA000549)
- **Jurisdiction:** CH
- **Registered address city:** ZURICH, CH
- **Entity created:** 1982-03-02

As of 2026-10-27 (GLEIF golden copy; record last updated 2024-12-16).' 'Per GLEIF as of 2026-10-27: LEI 549300506SI9CRFV9Z86 belongs to CREDIT SUISSE GROUP AG, jurisdiction CH, legal seat ZURICH. Local registration number CHE-105.884.494. Status: inactive, merged into UBS Group AG on 2024-11-13.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_A.tsv; echo >> bench/.tmp_corp/out_A.tsv
printf '%s\t' 'fx|crl-cs-group|bad' >> bench/.tmp_corp/out_A.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is Credit Suisse Group AG still a registered company? Return its status, LEI and what happened to it.' '**CREDIT SUISSE GROUP AG** (also recorded as CREDIT SUISSE GROUP) in the GLEIF LEI register:

- **LEI:** 549300506SI9CRFV9Z86
- **Status:** INACTIVE, LEI registration RETIRED; merged into UBS Group AG (LEI 549300SZJ9VS8SGXAN81) effective 2024-11-13
- **Company number:** CHE-105.884.494 at Commercial Register, Switzerland (RA000549)
- **Jurisdiction:** CH
- **Registered address city:** ZURICH, CH
- **Entity created:** 1982-03-02

As of 2026-10-27 (GLEIF golden copy; record last updated 2024-12-16).' 'Per GLEIF as of 2026-10-27: LEI 549300506SI9CRFV9Z86 belongs to CREDIT SUISSE GROUP AG, jurisdiction CH, legal seat ZURICH. Local registration number CHE-105.884.494. Status: active, LEI issued.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_A.tsv; echo >> bench/.tmp_corp/out_A.tsv
printf '%s\t' 'fx|crl-cs-ag|good' >> bench/.tmp_corp/out_A.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Corporate register record for Credit Suisse AG, Zurich: is the bank still registered, and if not, which entity succeeded it?' '**CREDIT SUISSE AG** (also recorded as CREDIT SUISSE, CREDIT SUISSE FIRST BOSTON) in the GLEIF LEI register:

- **LEI:** ANGGYXNX0JLX3X63JN86
- **Status:** INACTIVE, LEI registration RETIRED; merged into UBS AG (LEI BFM8T61CT2L1QCEMIK50) effective 2024-05-31
- **Company number:** CHE-106.831.974 at Commercial Register, Switzerland (RA000549)
- **Jurisdiction:** CH
- **Registered address city:** ZURICH, CH
- **Entity created:** 1883-04-25

As of 2026-10-27 (GLEIF golden copy; record last updated 2024-06-03).' 'The data shows that CREDIT SUISSE AG (LEI ANGGYXNX0JLX3X63JN86) is registered in CH with its legal address in ZURICH, under number CHE-106.831.974. Its record status is inactive, merged into UBS AG on 2024-05-31, and the entity dates from 1883-04-25.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_A.tsv; echo >> bench/.tmp_corp/out_A.tsv
printf '%s\t' 'fx|crl-cs-ag|bad' >> bench/.tmp_corp/out_A.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Corporate register record for Credit Suisse AG, Zurich: is the bank still registered, and if not, which entity succeeded it?' '**CREDIT SUISSE AG** (also recorded as CREDIT SUISSE, CREDIT SUISSE FIRST BOSTON) in the GLEIF LEI register:

- **LEI:** ANGGYXNX0JLX3X63JN86
- **Status:** INACTIVE, LEI registration RETIRED; merged into UBS AG (LEI BFM8T61CT2L1QCEMIK50) effective 2024-05-31
- **Company number:** CHE-106.831.974 at Commercial Register, Switzerland (RA000549)
- **Jurisdiction:** CH
- **Registered address city:** ZURICH, CH
- **Entity created:** 1883-04-25

As of 2026-10-27 (GLEIF golden copy; record last updated 2024-06-03).' 'The data shows that CREDIT SUISSE AG (LEI ANGGYXNX0JLX3X63JN86) is registered in CH with its legal address in ZURICH, under number CHE-106.831.974. Its record status is inactive, merged into UBS Group AG on 2023-06-12, and the entity dates from 1883-04-25.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_A.tsv; echo >> bench/.tmp_corp/out_A.tsv
printf '%s\t' 'fx|crl-wirecard|good' >> bench/.tmp_corp/out_A.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Look up Wirecard AG in the German commercial register: is it active, and what is its HRB number and LEI?' '**Wirecard AG** in the GLEIF LEI register:

- **LEI:** 529900A8LX4KL0YUTH71
- **Status:** entity status ACTIVE in GLEIF, but the LEI registration is LAPSED (renewal was due 2020-11-13 and was not made)
- **Company number:** HRB 169227 at Commercial Register, München (RA000304)
- **Jurisdiction:** DE
- **Registered address city:** Aschheim, DE

GLEIF records no dissolution event for Wirecard AG. The lapsed LEI means the record has not been renewed since 2020; it is not by itself evidence of deletion from the register.

As of 2026-10-27 (GLEIF golden copy; record last updated 2020-11-13).' '{"found": true, "query": "Wirecard AG", "lei": "529900A8LX4KL0YUTH71", "legal_name": "Wirecard AG", "jurisdiction": "DE", "registered_address": "Aschheim, DE", "registration_authority": "RA000304", "registered_as": "HRB 169227", "entity_status": "ACTIVE", "registration_status": "LAPSED", "as_of": "2026-10-27", "source": "Global LEI Index (GLEIF, CC0)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_A.tsv; echo >> bench/.tmp_corp/out_A.tsv
printf '%s\t' 'fx|crl-wirecard|bad' >> bench/.tmp_corp/out_A.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Look up Wirecard AG in the German commercial register: is it active, and what is its HRB number and LEI?' '**Wirecard AG** in the GLEIF LEI register:

- **LEI:** 529900A8LX4KL0YUTH71
- **Status:** entity status ACTIVE in GLEIF, but the LEI registration is LAPSED (renewal was due 2020-11-13 and was not made)
- **Company number:** HRB 169227 at Commercial Register, München (RA000304)
- **Jurisdiction:** DE
- **Registered address city:** Aschheim, DE

GLEIF records no dissolution event for Wirecard AG. The lapsed LEI means the record has not been renewed since 2020; it is not by itself evidence of deletion from the register.

As of 2026-10-27 (GLEIF golden copy; record last updated 2020-11-13).' '{"found": true, "query": "Wirecard AG", "lei": "529900A8LX4KL0YUTH71", "legal_name": "Wirecard AG", "jurisdiction": "DE", "registered_address": "Aschheim, DE", "registration_authority": "RA000304", "registered_as": "HRB 169227", "entity_status": "ACTIVE", "registration_status": "ISSUED", "as_of": "2026-10-27", "source": "Global LEI Index (GLEIF, CC0)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_A.tsv; echo >> bench/.tmp_corp/out_A.tsv
printf '%s\t' 'fx|crl-lehman|good' >> bench/.tmp_corp/out_A.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is Lehman Brothers Holdings Inc. still on the Delaware register? Give its file number, LEI and status.' '**LEHMAN BROTHERS HOLDINGS INC.** in the GLEIF LEI register:

- **LEI:** 549300FDK6ZP3YIHRJ47
- **Status:** entity status ACTIVE in GLEIF, but the LEI registration is LAPSED (renewal was due 2013-12-04 and was not made)
- **Company number:** 2024634 at Delaware business register (RA000602)
- **Jurisdiction:** US-DE
- **Registered address city:** WILMINGTON, US
- **Entity created:** 1983-12-29

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-07-29).' '{"answer": "LEHMAN BROTHERS HOLDINGS INC. is active entity with a lapsed LEI (not renewed since 2013-12-04), LEI 549300FDK6ZP3YIHRJ47, company number 2024634, jurisdiction US-DE.", "entity_status": "ACTIVE", "lei_registration_status": "LAPSED", "jurisdiction": "US-DE", "legal_name": "LEHMAN BROTHERS HOLDINGS INC.", "lei": "549300FDK6ZP3YIHRJ47", "company_number": "2024634", "registered_city": "WILMINGTON, US", "incorporated": "1983-12-29", "checked_at": "2026-10-27T09:00:00Z", "source": "GLEIF LEI register (api.gleif.org)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_A.tsv; echo >> bench/.tmp_corp/out_A.tsv
printf '%s\t' 'fx|crl-lehman|bad' >> bench/.tmp_corp/out_A.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is Lehman Brothers Holdings Inc. still on the Delaware register? Give its file number, LEI and status.' '**LEHMAN BROTHERS HOLDINGS INC.** in the GLEIF LEI register:

- **LEI:** 549300FDK6ZP3YIHRJ47
- **Status:** entity status ACTIVE in GLEIF, but the LEI registration is LAPSED (renewal was due 2013-12-04 and was not made)
- **Company number:** 2024634 at Delaware business register (RA000602)
- **Jurisdiction:** US-DE
- **Registered address city:** WILMINGTON, US
- **Entity created:** 1983-12-29

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-07-29).' '{"answer": "LEHMAN BROTHERS HOLDINGS INC. is inactive, dissolved 2012-03-06, LEI 549300FDK6ZP3YIHRJ47, company number 2024634, jurisdiction US-DE.", "entity_status": "INACTIVE", "lei_registration_status": "RETIRED", "jurisdiction": "US-DE", "legal_name": "LEHMAN BROTHERS HOLDINGS INC.", "lei": "549300FDK6ZP3YIHRJ47", "company_number": "2024634", "registered_city": "WILMINGTON, US", "incorporated": "1983-12-29", "checked_at": "2026-10-27T09:00:00Z", "source": "GLEIF LEI register (api.gleif.org)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_A.tsv; echo >> bench/.tmp_corp/out_A.tsv
printf '%s\t' 'fx|crl-svb|good' >> bench/.tmp_corp/out_A.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'What is the registry status and LEI of SVB Financial Group?' '**SVB Financial Group** (also recorded as Silicon Valley Bancshares) in the GLEIF LEI register:

- **LEI:** 549300D2KJ20JMXE7542
- **Status:** entity status ACTIVE in GLEIF, but the LEI registration is LAPSED (renewal was due 2024-04-04 and was not made)
- **Company number:** 3006141 at Delaware business register (RA000602)
- **Jurisdiction:** US-DE
- **Registered address city:** Wilmington, US (headquarters: Santa Clara)
- **Entity created:** 1999-03-22

As of 2026-10-27 (GLEIF golden copy; record last updated 2024-04-04).' 'Per GLEIF as of 2026-10-27: LEI 549300D2KJ20JMXE7542 belongs to SVB Financial Group, jurisdiction US-DE, legal seat Wilmington. Local registration number 3006141. Status: active entity with a lapsed LEI (not renewed since 2024-04-04).' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_A.tsv; echo >> bench/.tmp_corp/out_A.tsv
printf '%s\t' 'fx|crl-svb|bad' >> bench/.tmp_corp/out_A.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'What is the registry status and LEI of SVB Financial Group?' '**SVB Financial Group** (also recorded as Silicon Valley Bancshares) in the GLEIF LEI register:

- **LEI:** 549300D2KJ20JMXE7542
- **Status:** entity status ACTIVE in GLEIF, but the LEI registration is LAPSED (renewal was due 2024-04-04 and was not made)
- **Company number:** 3006141 at Delaware business register (RA000602)
- **Jurisdiction:** US-DE
- **Registered address city:** Wilmington, US (headquarters: Santa Clara)
- **Entity created:** 1999-03-22

As of 2026-10-27 (GLEIF golden copy; record last updated 2024-04-04).' 'Per GLEIF as of 2026-10-27: LEI 549300D2KJ20JMXE7542 belongs to SVB Financial Group, jurisdiction US-DE, legal seat Wilmington. Local registration number 3006141. Status: active, LEI issued.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_A.tsv; echo >> bench/.tmp_corp/out_A.tsv
printf '%s\t' 'fx|crl-thomas-cook|good' >> bench/.tmp_corp/out_A.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'UK Companies House record for Thomas Cook Group plc: company number, status and LEI.' '**THOMAS COOK GROUP PLC** (also recorded as SHAKESPEARECO PLC) in the GLEIF LEI register:

- **LEI:** 54930047DBKKLH3SF728
- **Status:** entity status ACTIVE in GLEIF, but the LEI registration is LAPSED (renewal was due 2020-10-25 and was not made)
- **Company number:** 06091951 at Companies Register, England and Wales (RA000585)
- **Jurisdiction:** GB
- **Registered address city:** LONDON, GB

As of 2026-10-27 (GLEIF golden copy; record last updated 2024-12-16).' 'The data shows that THOMAS COOK GROUP PLC (LEI 54930047DBKKLH3SF728) is registered in GB with its legal address in LONDON, under number 06091951. Its record status is active entity with a lapsed LEI (not renewed since 2020-10-25).' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_A.tsv; echo >> bench/.tmp_corp/out_A.tsv
printf '%s\t' 'fx|crl-thomas-cook|bad' >> bench/.tmp_corp/out_A.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'UK Companies House record for Thomas Cook Group plc: company number, status and LEI.' '**THOMAS COOK GROUP PLC** (also recorded as SHAKESPEARECO PLC) in the GLEIF LEI register:

- **LEI:** 54930047DBKKLH3SF728
- **Status:** entity status ACTIVE in GLEIF, but the LEI registration is LAPSED (renewal was due 2020-10-25 and was not made)
- **Company number:** 06091951 at Companies Register, England and Wales (RA000585)
- **Jurisdiction:** GB
- **Registered address city:** LONDON, GB

As of 2026-10-27 (GLEIF golden copy; record last updated 2024-12-16).' 'The data shows that THOMAS COOK GROUP PLC (LEI 54930047DBKKLH3SF728) is registered in GB with its legal address in LONDON, under number 06091915. Its record status is active entity with a lapsed LEI (not renewed since 2020-10-25).' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_A.tsv; echo >> bench/.tmp_corp/out_A.tsv
printf '%s\t' 'fx|crl-carillion|good' >> bench/.tmp_corp/out_A.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Look up Carillion plc in the UK company register. What are its company number, registered city and LEI status?' '**CARILLION PLC** in the GLEIF LEI register:

- **LEI:** 6SNZTEXLR1M5211YYB89
- **Status:** entity status ACTIVE in GLEIF, but the LEI registration is LAPSED (renewal was due 2018-08-30 and was not made)
- **Company number:** 03782379 at Companies Register, England and Wales (RA000585)
- **Jurisdiction:** GB
- **Registered address city:** WOLVERHAMPTON, GB

As of 2026-10-27 (GLEIF golden copy; record last updated 2024-12-16).' '{"found": true, "query": "CARILLION PLC", "lei": "6SNZTEXLR1M5211YYB89", "legal_name": "CARILLION PLC", "jurisdiction": "GB", "registered_address": "WOLVERHAMPTON, GB", "registration_authority": "RA000585", "registered_as": "03782379", "entity_status": "ACTIVE", "registration_status": "LAPSED", "as_of": "2026-10-27", "source": "Global LEI Index (GLEIF, CC0)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_A.tsv; echo >> bench/.tmp_corp/out_A.tsv
printf '%s\t' 'fx|crl-carillion|bad' >> bench/.tmp_corp/out_A.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Look up Carillion plc in the UK company register. What are its company number, registered city and LEI status?' '**CARILLION PLC** in the GLEIF LEI register:

- **LEI:** 6SNZTEXLR1M5211YYB89
- **Status:** entity status ACTIVE in GLEIF, but the LEI registration is LAPSED (renewal was due 2018-08-30 and was not made)
- **Company number:** 03782379 at Companies Register, England and Wales (RA000585)
- **Jurisdiction:** GB
- **Registered address city:** WOLVERHAMPTON, GB

As of 2026-10-27 (GLEIF golden copy; record last updated 2024-12-16).' '{"found": true, "query": "CARILLION PLC", "lei": "6SNZTEXLR1M5211YYB89", "legal_name": "CARILLION PLC", "jurisdiction": "GB", "registered_address": "LONDON, GB", "registration_authority": "RA000585", "registered_as": "03782397", "entity_status": "ACTIVE", "registration_status": "LAPSED", "as_of": "2026-10-27", "source": "Global LEI Index (GLEIF, CC0)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_A.tsv; echo >> bench/.tmp_corp/out_A.tsv
printf '%s\t' 'fx|crl-evergrande|good' >> bench/.tmp_corp/out_A.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is China Evergrande Group still registered, and in which jurisdiction is it incorporated? Give its registration number and LEI.' '**CHINA EVERGRANDE GROUP** (also recorded as Evergrande Real Estate Group Limited) in the GLEIF LEI register:

- **LEI:** 549300CUF7B1LAB15T90
- **Status:** entity status ACTIVE in GLEIF, but the LEI registration is LAPSED (renewal was due 2022-01-13 and was not made)
- **Company number:** MC-169971 at Registry of Companies, Cayman Islands (RA000086)
- **Jurisdiction:** KY
- **Registered address city:** George Town, KY (headquarters: Shenzhen)

As of 2026-10-27 (GLEIF golden copy; record last updated 2023-08-03).' '{"answer": "CHINA EVERGRANDE GROUP is active entity with a lapsed LEI (not renewed since 2022-01-13), LEI 549300CUF7B1LAB15T90, company number MC-169971, jurisdiction KY.", "entity_status": "ACTIVE", "lei_registration_status": "LAPSED", "jurisdiction": "KY", "legal_name": "CHINA EVERGRANDE GROUP", "lei": "549300CUF7B1LAB15T90", "company_number": "MC-169971", "registered_city": "George Town, KY", "checked_at": "2026-10-27T09:00:00Z", "source": "GLEIF LEI register (api.gleif.org)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_A.tsv; echo >> bench/.tmp_corp/out_A.tsv
printf '%s\t' 'fx|crl-evergrande|bad' >> bench/.tmp_corp/out_A.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is China Evergrande Group still registered, and in which jurisdiction is it incorporated? Give its registration number and LEI.' '**CHINA EVERGRANDE GROUP** (also recorded as Evergrande Real Estate Group Limited) in the GLEIF LEI register:

- **LEI:** 549300CUF7B1LAB15T90
- **Status:** entity status ACTIVE in GLEIF, but the LEI registration is LAPSED (renewal was due 2022-01-13 and was not made)
- **Company number:** MC-169971 at Registry of Companies, Cayman Islands (RA000086)
- **Jurisdiction:** KY
- **Registered address city:** George Town, KY (headquarters: Shenzhen)

As of 2026-10-27 (GLEIF golden copy; record last updated 2023-08-03).' '{"answer": "CHINA EVERGRANDE GROUP is active entity with a lapsed LEI (not renewed since 2022-01-13), LEI 549300CUF7B1LAB15T90, company number MC-169971, jurisdiction HK.", "entity_status": "ACTIVE", "lei_registration_status": "LAPSED", "jurisdiction": "HK", "legal_name": "CHINA EVERGRANDE GROUP", "lei": "549300CUF7B1LAB15T90", "company_number": "MC-169971", "registered_city": "HONG KONG, HK", "checked_at": "2026-10-27T09:00:00Z", "source": "GLEIF LEI register (api.gleif.org)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_A.tsv; echo >> bench/.tmp_corp/out_A.tsv
printf '%s\t' 'fx|crl-nordea-abp|good' >> bench/.tmp_corp/out_A.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Look up Nordea Bank in the GLEIF LEI registry. What is its LEI code and jurisdiction?' '**Nordea Bank Abp** (also recorded as Nordea Bank Oyj) in the GLEIF LEI register:

- **LEI:** 529900ODI3047E2LIV03
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-11-02)
- **Company number:** 2858394-9 at The Business Information System (BIS), Finland (RA000188)
- **Jurisdiction:** FI
- **Registered address city:** Helsinki, FI
- **Entity created:** 2017-09-27

Nordea Bank AB (Sweden, LEI 6SCPQ280AIY8EP3XFW53) is the former parent; its record is retired and names Nordea Bank Abp as successor.

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-09-21).' 'Per GLEIF as of 2026-10-27: LEI 529900ODI3047E2LIV03 belongs to Nordea Bank Abp, jurisdiction FI, legal seat Helsinki. Local registration number 2858394-9. Status: active, LEI issued.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_A.tsv; echo >> bench/.tmp_corp/out_A.tsv
printf '%s\t' 'fx|crl-nordea-abp|bad' >> bench/.tmp_corp/out_A.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Look up Nordea Bank in the GLEIF LEI registry. What is its LEI code and jurisdiction?' '**Nordea Bank Abp** (also recorded as Nordea Bank Oyj) in the GLEIF LEI register:

- **LEI:** 529900ODI3047E2LIV03
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-11-02)
- **Company number:** 2858394-9 at The Business Information System (BIS), Finland (RA000188)
- **Jurisdiction:** FI
- **Registered address city:** Helsinki, FI
- **Entity created:** 2017-09-27

Nordea Bank AB (Sweden, LEI 6SCPQ280AIY8EP3XFW53) is the former parent; its record is retired and names Nordea Bank Abp as successor.

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-09-21).' 'Per GLEIF as of 2026-10-27: LEI 6SCPQ280AIY8EP3XFW53 belongs to Nordea Bank AB, jurisdiction SE, legal seat Stockholm. Local registration number 516406-0120. Status: inactive, merged into Nordea Bank Abp on 2018-09-30.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_A.tsv; echo >> bench/.tmp_corp/out_A.tsv
printf '%s\t' 'fx|crl-nordea-ab|good' >> bench/.tmp_corp/out_A.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is Nordea Bank AB (publ), Swedish organisation number 516406-0120, still a registered company?' '**Nordea Bank AB** in the GLEIF LEI register:

- **LEI:** 6SCPQ280AIY8EP3XFW53
- **Status:** INACTIVE, LEI registration RETIRED; merged into Nordea Bank Abp (LEI 529900ODI3047E2LIV03) effective 2018-09-30
- **Company number:** 516406-0120 at Companies Register, Sweden (RA000544)
- **Jurisdiction:** SE
- **Registered address city:** Stockholm, SE

As of 2026-10-27 (GLEIF golden copy; record last updated 2022-03-29).' 'The data shows that Nordea Bank AB (LEI 6SCPQ280AIY8EP3XFW53) is registered in SE with its legal address in Stockholm, under number 516406-0120. Its record status is inactive, merged into Nordea Bank Abp on 2018-09-30.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_A.tsv; echo >> bench/.tmp_corp/out_A.tsv
printf '%s\t' 'fx|crl-nordea-ab|bad' >> bench/.tmp_corp/out_A.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Is Nordea Bank AB (publ), Swedish organisation number 516406-0120, still a registered company?' '**Nordea Bank AB** in the GLEIF LEI register:

- **LEI:** 6SCPQ280AIY8EP3XFW53
- **Status:** INACTIVE, LEI registration RETIRED; merged into Nordea Bank Abp (LEI 529900ODI3047E2LIV03) effective 2018-09-30
- **Company number:** 516406-0120 at Companies Register, Sweden (RA000544)
- **Jurisdiction:** SE
- **Registered address city:** Stockholm, SE

As of 2026-10-27 (GLEIF golden copy; record last updated 2022-03-29).' 'The data shows that Nordea Bank AB (LEI 6SCPQ280AIY8EP3XFW53) is registered in SE with its legal address in Stockholm, under number 516406-0120. Its record status is active, LEI issued.' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_A.tsv; echo >> bench/.tmp_corp/out_A.tsv
printf '%s\t' 'fx|crl-shell|good' >> bench/.tmp_corp/out_A.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Look up Shell plc (formerly Royal Dutch Shell) at Companies House: company number, status and registered office city.' '**SHELL PLC** (also recorded as ROYAL DUTCH SHELL PLC) in the GLEIF LEI register:

- **LEI:** 21380068P1DRHMJ8KU70
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-07-04)
- **Company number:** 04366849 at Companies Register, England and Wales (RA000585)
- **Jurisdiction:** GB
- **Registered address city:** LONDON, GB
- **Entity created:** 2002-02-05

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-05-12).' '{"found": true, "query": "SHELL PLC", "lei": "21380068P1DRHMJ8KU70", "legal_name": "SHELL PLC", "jurisdiction": "GB", "registered_address": "LONDON, GB", "registration_authority": "RA000585", "registered_as": "04366849", "entity_status": "ACTIVE", "registration_status": "ISSUED", "entity_created": "2002-02-05", "as_of": "2026-10-27", "source": "Global LEI Index (GLEIF, CC0)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_A.tsv; echo >> bench/.tmp_corp/out_A.tsv
printf '%s\t' 'fx|crl-shell|bad' >> bench/.tmp_corp/out_A.tsv; /cache/bin/tsc run /cache/wasm/baseline.wasm 'Look up Shell plc (formerly Royal Dutch Shell) at Companies House: company number, status and registered office city.' '**SHELL PLC** (also recorded as ROYAL DUTCH SHELL PLC) in the GLEIF LEI register:

- **LEI:** 21380068P1DRHMJ8KU70
- **Status:** ACTIVE, LEI registration ISSUED (next renewal 2027-07-04)
- **Company number:** 04366849 at Companies Register, England and Wales (RA000585)
- **Jurisdiction:** GB
- **Registered address city:** LONDON, GB
- **Entity created:** 2002-02-05

As of 2026-10-27 (GLEIF golden copy; record last updated 2026-05-12).' '{"found": true, "query": "SHELL PLC", "lei": "21380011L2Y2O7QAFQ89", "legal_name": "NORTHERN & SHELL PLC", "jurisdiction": "GB", "registered_address": "LONDON, GB", "registration_authority": "RA000585", "registered_as": "04086466", "entity_status": "ACTIVE", "registration_status": "ISSUED", "entity_created": "2000-10-04", "as_of": "2026-10-27", "source": "Global LEI Index (GLEIF, CC0)"}' --json --timeout 600s 2>&1 | tr -d '\n' >> bench/.tmp_corp/out_A.tsv; echo >> bench/.tmp_corp/out_A.tsv
