# name, country, lat, lon, date, us (Fahrenheit question)
P = """Lisbon|Portugal|38.72|-9.14|2025-03-10|0
Reykjavik|Iceland|64.15|-21.94|2025-11-18|0
Singapore|Singapore|1.35|103.82|2025-12-03|0
Nairobi|Kenya|-1.29|36.82|2025-04-22|0
Sydney|Australia|-33.87|151.21|2025-07-08|0
Buenos Aires|Argentina|-34.60|-58.38|2026-01-14|0
Cape Town|South Africa|-33.92|18.42|2025-06-15|0
Phoenix|United States|33.45|-112.07|2025-07-20|1
Anchorage|United States|61.22|-149.90|2026-01-05|1
Mumbai|India|19.08|72.88|2025-07-16|0
Tokyo|Japan|35.68|139.69|2025-08-11|0
Moscow|Russia|55.76|37.62|2026-02-09|0
Dubai|United Arab Emirates|25.20|55.27|2025-08-02|0
Lima|Peru|-12.05|-77.04|2025-09-23|0
Auckland|New Zealand|-36.85|174.76|2025-05-27|0
Santiago|Chile|-33.45|-70.67|2025-06-30|0
Johannesburg|South Africa|-26.20|28.05|2025-12-19|0
Perth|Australia|-31.95|115.86|2026-02-02|0
Chicago|United States|41.88|-87.63|2025-12-14|1
Miami|United States|25.76|-80.19|2025-09-04|1
Denver|United States|39.74|-104.99|2026-03-18|1
Seattle|United States|47.61|-122.33|2025-11-06|1
Toronto|Canada|43.65|-79.38|2026-01-28|0
Mexico City|Mexico|19.43|-99.13|2025-08-27|0
Bogota|Colombia|4.71|-74.07|2025-10-21|0
Sao Paulo|Brazil|-23.55|-46.63|2026-01-30|0
Manaus|Brazil|-3.12|-60.02|2025-03-26|0
Lagos|Nigeria|6.52|3.38|2025-06-18|0
Cairo|Egypt|30.04|31.24|2025-05-13|0
Riyadh|Saudi Arabia|24.71|46.68|2025-07-29|0
Delhi|India|28.61|77.21|2025-05-31|0
Kolkata|India|22.57|88.36|2025-09-09|0
Bangkok|Thailand|13.76|100.50|2025-10-02|0
Jakarta|Indonesia|-6.21|106.85|2026-01-21|0
Manila|Philippines|14.60|120.98|2025-07-24|0
Hong Kong|China|22.32|114.17|2025-06-11|0
Beijing|China|39.90|116.41|2025-07-30|0
Seoul|South Korea|37.57|126.98|2025-07-17|0
Ulaanbaatar|Mongolia|47.89|106.91|2026-01-10|0
Novosibirsk|Russia|55.03|82.92|2025-12-27|0
Helsinki|Finland|60.17|24.94|2026-03-04|0
Oslo|Norway|59.91|10.75|2025-10-14|0
London|United Kingdom|51.51|-0.13|2026-04-07|0
Paris|France|48.86|2.35|2025-07-01|0
Berlin|Germany|52.52|13.40|2025-09-15|0
Madrid|Spain|40.42|-3.70|2025-08-16|0
Rome|Italy|41.90|12.50|2025-11-25|0
Athens|Greece|37.98|23.73|2026-02-17|0
Istanbul|Turkey|41.01|28.98|2025-12-08|0
Tehran|Iran|35.69|51.39|2026-04-15|0
Karachi|Pakistan|24.86|67.01|2025-06-25|0
Colombo|Sri Lanka|6.93|79.86|2025-05-20|0
Darwin|Australia|-12.46|130.84|2026-02-24|0
Hobart|Australia|-42.88|147.33|2025-08-19|0
Wellington|New Zealand|-41.29|174.78|2026-05-12|0
Christchurch|New Zealand|-43.53|172.64|2025-07-03|0
Montevideo|Uruguay|-34.90|-56.16|2026-06-09|0
La Paz|Bolivia|-16.50|-68.15|2025-11-11|0
Quito|Ecuador|-0.18|-78.47|2026-03-25|0
Havana|Cuba|23.11|-82.37|2025-10-09|0
Honolulu|United States|21.31|-157.86|2026-02-12|1
Vancouver|Canada|49.28|-123.12|2026-05-21|0
Winnipeg|Canada|49.90|-97.14|2026-02-03|0
Fairbanks|United States|64.84|-147.72|2025-12-22|1
Ushuaia|Argentina|-54.80|-68.30|2026-07-14|0
Antananarivo|Madagascar|-18.88|47.51|2026-01-08|0
Dakar|Senegal|14.72|-17.47|2025-08-30|0
Addis Ababa|Ethiopia|9.03|38.74|2026-07-22|0
Kinshasa|DR Congo|-4.44|15.27|2026-04-29|0
Windhoek|Namibia|-22.56|17.08|2026-03-11|0"""
PLACES = [dict(zip(["name","country","lat","lon","date","us"], l.split("|"))) for l in P.splitlines()]
