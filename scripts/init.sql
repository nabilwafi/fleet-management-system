\c fleet_management;


CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "postgis" SCHEMA public;


CREATE OR REPLACE FUNCTION calculate_distance(
    lat1 DECIMAL(10,8),
    lon1 DECIMAL(11,8),
    lat2 DECIMAL(10,8),
    lon2 DECIMAL(11,8)
) RETURNS DECIMAL(10,2) AS $$
DECLARE
    earth_radius CONSTANT DECIMAL := 6371000;
    dlat DECIMAL;
    dlon DECIMAL;
    a DECIMAL;
    c DECIMAL;
BEGIN
    dlat := RADIANS(lat2 - lat1);
    dlon := RADIANS(lon2 - lon1);
    a := SIN(dlat/2) * SIN(dlat/2) + 
         COS(RADIANS(lat1)) * COS(RADIANS(lat2)) * 
         SIN(dlon/2) * SIN(dlon/2);
    c := 2 * ATAN2(SQRT(a), SQRT(1-a));
    
    RETURN earth_radius * c;
END;
$$ LANGUAGE plpgsql IMMUTABLE;


GRANT ALL PRIVILEGES ON DATABASE fleet_management TO postgres;
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO postgres;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO postgres;


CREATE TABLE IF NOT EXISTS geofences (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    center_latitude DECIMAL(10,8) NOT NULL,
    center_longitude DECIMAL(11,8) NOT NULL,
    radius DECIMAL(10,2) NOT NULL,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);


INSERT INTO geofences (name, center_latitude, center_longitude, radius) 
VALUES ('Jakarta Center', -6.2088, 106.8456, 50.0)
ON CONFLICT DO NOTHING;


CREATE TABLE IF NOT EXISTS geofence_audit_logs (
    id SERIAL PRIMARY KEY,
    vehicle_id VARCHAR(50) NOT NULL,
    event_type VARCHAR(50) NOT NULL,
    geofence_id INTEGER REFERENCES geofences(id),
    latitude DECIMAL(10,8) NOT NULL,
    longitude DECIMAL(11,8) NOT NULL,
    timestamp BIGINT NOT NULL,
    processed_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    additional_data JSONB
);


CREATE INDEX IF NOT EXISTS idx_geofence_audit_logs_vehicle_id ON geofence_audit_logs(vehicle_id);
CREATE INDEX IF NOT EXISTS idx_geofence_audit_logs_event_type ON geofence_audit_logs(event_type);
CREATE INDEX IF NOT EXISTS idx_geofence_audit_logs_timestamp ON geofence_audit_logs(timestamp);
CREATE INDEX IF NOT EXISTS idx_geofence_audit_logs_processed_at ON geofence_audit_logs(processed_at);


CREATE OR REPLACE FUNCTION log_geofence_event(
    p_vehicle_id VARCHAR(50),
    p_event_type VARCHAR(50),
    p_geofence_id INTEGER,
    p_latitude DECIMAL(10,8),
    p_longitude DECIMAL(11,8),
    p_timestamp BIGINT,
    p_additional_data JSONB DEFAULT NULL
) RETURNS INTEGER AS $$
DECLARE
    log_id INTEGER;
BEGIN
    INSERT INTO geofence_audit_logs (
        vehicle_id, event_type, geofence_id, 
        latitude, longitude, timestamp, additional_data
    ) VALUES (
        p_vehicle_id, p_event_type, p_geofence_id,
        p_latitude, p_longitude, p_timestamp, p_additional_data
    ) RETURNING id INTO log_id;
    
    RETURN log_id;
END;
$$ LANGUAGE plpgsql;


DO $$
BEGIN
    RAISE NOTICE 'Fleet Management Database initialized successfully!';
    RAISE NOTICE 'Default geofence created: Jakarta Center (-6.2088, 106.8456) with 50m radius';
    RAISE NOTICE 'Audit logging functions and tables created';
END $$;