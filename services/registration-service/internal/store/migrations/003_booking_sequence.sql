CREATE SEQUENCE IF NOT EXISTS registration_booking_seq
    START WITH 10000;

SELECT setval(
    'registration_booking_seq',
    GREATEST(
        10000,
        COALESCE(
            MAX(split_part(booking_ref, '-', 3)::bigint) + 1,
            10000
        )
    ),
    false
)
FROM registrations
WHERE booking_ref ~ '^CP-[0-9]+-[0-9]+$';
