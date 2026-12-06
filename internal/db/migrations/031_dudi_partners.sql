-- T1.4/PKL-01: DUDI partners master. Geofence check-in already validates
-- coordinates server-side (Haversine); this table holds the partner list so
-- the read model is tabular. Populated by syncDomain from app_state.

CREATE TABLE IF NOT EXISTS dudi_partners (
    app_id TEXT PRIMARY KEY,
    name TEXT NOT NULL DEFAULT '',
    address TEXT NOT NULL DEFAULT '',
    lat DOUBLE PRECISION,
    lng DOUBLE PRECISION,
    contact TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);