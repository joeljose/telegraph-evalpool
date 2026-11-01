# Second pull, 2026-11-01: new places and dates for the evaluation-pool add-on
# (evalpool/weather_addon.py). Same columns as places.py; none of these names is in it.
# Weighted to places with changeable weather (mountains, coasts, storm tracks), since
# the add-on needs forecasts that missed.
P = """Boston|United States|42.36|-71.06|2025-03-17|1
Minneapolis|United States|44.98|-93.27|2025-04-14|1
Salt Lake City|United States|40.76|-111.89|2025-10-13|1
Oklahoma City|United States|35.47|-97.52|2025-05-19|1
Kansas City|United States|39.10|-94.58|2025-06-06|1
Dallas|United States|32.78|-96.80|2025-04-02|1
Atlanta|United States|33.75|-84.39|2025-08-12|1
Nashville|United States|36.16|-86.78|2026-04-21|1
Albuquerque|United States|35.08|-106.65|2025-07-26|1
Rapid City|United States|44.08|-103.23|2025-05-08|1
Billings|United States|45.78|-108.50|2026-03-09|1
Buffalo|United States|42.89|-78.88|2025-11-30|1
Detroit|United States|42.33|-83.05|2026-02-16|1
Omaha|United States|41.26|-95.94|2025-09-21|1
Cheyenne|United States|41.14|-104.82|2026-04-03|1
Duluth|United States|46.79|-92.10|2025-10-27|1
Calgary|Canada|51.05|-114.07|2025-09-02|0
Edmonton|Canada|53.55|-113.49|2026-03-26|0
Halifax|Canada|44.65|-63.57|2025-12-11|0
St. John's|Canada|47.56|-52.71|2026-01-19|0
Montreal|Canada|45.50|-73.57|2025-04-28|0
Regina|Canada|50.45|-104.61|2025-06-23|0
Bergen|Norway|60.39|5.32|2025-10-06|0
Tromso|Norway|69.65|18.96|2026-02-27|0
Glasgow|United Kingdom|55.86|-4.25|2025-12-30|0
Dublin|Ireland|53.35|-6.26|2026-01-24|0
Brest|France|48.39|-4.49|2025-11-03|0
Innsbruck|Austria|47.27|11.39|2025-06-19|0
Zurich|Switzerland|47.38|8.54|2026-05-04|0
Munich|Germany|48.14|11.58|2025-07-23|0
Vienna|Austria|48.21|16.37|2025-09-13|0
Prague|Czechia|50.08|14.44|2026-03-14|0
Warsaw|Poland|52.23|21.01|2025-08-07|0
Kyiv|Ukraine|50.45|30.52|2026-04-11|0
Bucharest|Romania|44.43|26.10|2025-05-25|0
Belgrade|Serbia|44.79|20.45|2026-06-15|0
Milan|Italy|45.46|9.19|2025-10-22|0
Marseille|France|43.30|5.37|2026-02-06|0
Barcelona|Spain|41.39|2.17|2025-09-28|0
Porto|Portugal|41.15|-8.61|2026-03-03|0
Copenhagen|Denmark|55.68|12.57|2025-11-14|0
Stockholm|Sweden|59.33|18.07|2026-04-26|0
Riga|Latvia|56.95|24.11|2025-07-11|0
Edinburgh|United Kingdom|55.95|-3.19|2026-05-18|0
Geneva|Switzerland|46.20|6.15|2025-08-22|0
Sapporo|Japan|43.06|141.35|2026-01-13|0
Osaka|Japan|34.69|135.50|2025-09-05|0
Busan|South Korea|35.18|129.08|2025-08-25|0
Shanghai|China|31.23|121.47|2025-06-27|0
Chengdu|China|30.57|104.07|2026-07-08|0
Kathmandu|Nepal|27.72|85.32|2025-07-04|0
Almaty|Kazakhstan|43.24|76.89|2026-04-17|0
Tashkent|Uzbekistan|41.30|69.24|2025-03-21|0
Kabul|Afghanistan|34.56|69.21|2026-03-20|0
Baku|Azerbaijan|40.41|49.87|2025-11-09|0
Tbilisi|Georgia|41.72|44.79|2026-05-27|0
Yerevan|Armenia|40.18|44.51|2025-10-31|0
Islamabad|Pakistan|33.68|73.05|2025-08-15|0
Harbin|China|45.80|126.53|2026-04-06|0
Vladivostok|Russia|43.12|131.89|2025-09-17|0
Irkutsk|Russia|52.29|104.28|2026-05-09|0
Algiers|Algeria|36.75|3.06|2026-01-31|0
Tunis|Tunisia|36.81|10.18|2025-10-17|0
Casablanca|Morocco|33.57|-7.59|2026-02-21|0
Amman|Jordan|31.95|35.93|2026-03-29|0
Beirut|Lebanon|33.89|35.50|2025-12-04|0
Kampala|Uganda|0.35|32.58|2025-04-09|0
Lusaka|Zambia|-15.39|28.32|2026-01-03|0
Harare|Zimbabwe|-17.83|31.05|2025-11-22|0
Durban|South Africa|-29.86|31.02|2026-06-02|0
Brisbane|Australia|-27.47|153.03|2026-02-11|0
Adelaide|Australia|-34.93|138.60|2025-10-09|0
Melbourne|Australia|-37.81|144.96|2025-12-17|0
Canberra|Australia|-35.28|149.13|2026-08-13|0
Queenstown|New Zealand|-45.03|168.66|2025-09-10|0
Mendoza|Argentina|-32.89|-68.83|2026-07-30|0
Cordoba|Argentina|-31.42|-64.18|2025-11-26|0
Porto Alegre|Brazil|-30.03|-51.23|2026-05-14|0
Curitiba|Brazil|-25.43|-49.27|2025-08-04|0
Punta Arenas|Chile|-53.16|-70.91|2026-09-15|0"""
PLACES = [dict(zip(["name", "country", "lat", "lon", "date", "us"], l.split("|"))) for l in P.splitlines()]
