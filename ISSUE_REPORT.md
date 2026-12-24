# StayNest Booking — Round 2 Issue Report

Vacation rental discovery, date-range availability, reservations, and host dashboard.

Total challenges: **21** across **6 segregated categories** (Frontend, Backend, Database / MongoDB, Authentication, Redis, Cloudinary).


## Frontend

| # | Issue | Severity | Reproduction & Expected Fix |
|---|---|---|---|
| 01 | Broken property thumbnail fallback | Low | Open `/properties` with an empty `thumbnailUrl`; card shows broken image icon. |
| 02 | Checkout date before check-in date allowed in UI | Low | Select `checkOut` earlier than `checkIn`; UI submits instead of validating `checkOut > checkIn`. |
| 03 | Rapid city tab switch displays previous city's properties | High | Click `Goa` (slow) then `Manali`. Delayed `Goa` response overwrites `Manali`. |
| 04 | Review star rating displays off-by-one (`rating - 1`) | Low | Render a 5-star property; `Array(rating - 1)` displays only 4 stars. |

## Backend

| # | Issue | Severity | Reproduction & Expected Fix |
|---|---|---|---|
| 05 | Overlapping date-range booking allowed | High | Book a property for Dec 25–28, then book Dec 26–29; backend skips overlap check. |
| 06 | Total price trusts client-sent `nights` instead of dates | High | Send `nights: 1` for a 5-night date range in `POST /api/bookings`; server charges 1 night. |
| 07 | Host can book their own property to inflate ratings | Moderate | Submit a booking as the property's owner; missing `property.HostID != userID` check. |
| 08 | Cancelling past booking sets full-refund status | Moderate | Cancel a booking whose `checkIn` already passed; backend marks it `refunded`. |

## Database / MongoDB

| # | Issue | Severity | Reproduction & Expected Fix |
|---|---|---|---|
| 09 | City filter reads all properties and filters in Go | Moderate | Query `GET /api/properties?city=Goa`. MongoDB `Find` queries `{}` instead of filtering by `city`. |
| 10 | `checkIn`/`checkOut` saved as strings breaking overlap queries | Moderate | Create a booking; dates persist as strings instead of `time.Time`. |
| 11 | Deleted listings still appear in `GET /api/properties` | Low | Mark a listing `isDeleted: true`; public query omits `isDeleted: {$ne: true}`. |

## Authentication

| # | Issue | Severity | Reproduction & Expected Fix |
|---|---|---|---|
| 12 | Guest user sees Host/Admin listing controls | Moderate | Log in as `guest` and open `/admin`; Create Property button is visible and returns `403`. |
| 13 | Missing password visibility toggle on login | Low | Password input on `/login` has no eye toggle button. |
| 14 | Email lookup during login is case-sensitive | Low | Register `Guest@Stay.com` and log in with `guest@stay.com`; fails with `401`. |

## Redis

| # | Issue | Severity | Reproduction & Expected Fix |
|---|---|---|---|
| 15 | Availability cache key ignores `checkIn` and `checkOut` dates | Moderate | Check availability for Dec 25–26 then Jan 10–12; same key returns stale availability. |
| 16 | App panics when Redis is disabled (`REDIS_DISABLED=true`) | Low | Set `REDIS_DISABLED=true` and call `GET /api/properties/trending`; nil `RedisClient` panics. |
| 17 | Trending properties `ZRemRangeByRank` trims top properties | High | Record >100 views; `ZRemRangeByRank(ctx, key, 100, -1)` evicts top properties instead of `(0, -101)`. |
| 18 | Host price update does not invalidate property cache | Moderate | Update nightly rate in Admin; public listing shows old cached price. |

## Cloudinary

| # | Issue | Severity | Reproduction & Expected Fix |
|---|---|---|---|
| 19 | Wrong multipart field name (`photo`) breaks uploads | Low | `uploadImage` sends `photo` while `UploadImage` expects `image`, returning `400`. |
| 20 | Oversized upload returns raw SDK `500` instead of `400` | Moderate | Upload >10MB file; backend returns `500` with internal error instead of `400`. |
| 21 | Double-click on Create Listing uploads duplicate photos | High | Submit button lacks `disabled={loading}` during slow Cloudinary upload, firing duplicate uploads. |
