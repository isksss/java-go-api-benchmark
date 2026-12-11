package io.github.isksss.swms.jpa.entity;

import java.time.Instant;

import jakarta.persistence.Column;
import jakarta.persistence.Entity;
import jakarta.persistence.GeneratedValue;
import jakarta.persistence.GenerationType;
import jakarta.persistence.Id;
import jakarta.persistence.Table;

@Entity(name = "Location")
@Table(name = "locations")
public class LocationEntity {

    @Id
    @GeneratedValue(strategy = GenerationType.IDENTITY)
    @Column(name = "location_id")
    private Long locationId;

    @Column(name = "warehouse_id")
    private long warehouseId;

    @Column(name = "zone_id")
    private long zoneId;

    @Column(name = "location_code")
    private String locationCode;

    @Column(name = "location_type")
    private String locationType;

    @Column(name = "is_active")
    private boolean active;

    @Column(name = "created_at")
    private Instant createdAt;

    @Column(name = "updated_at")
    private Instant updatedAt;

    protected LocationEntity() {
    }

    public Long getLocationId() {
        return locationId;
    }

    public long getWarehouseId() {
        return warehouseId;
    }

    public long getZoneId() {
        return zoneId;
    }

    public String getLocationCode() {
        return locationCode;
    }

    public String getLocationType() {
        return locationType;
    }

    public boolean isActive() {
        return active;
    }

    public Instant getCreatedAt() {
        return createdAt;
    }

    public Instant getUpdatedAt() {
        return updatedAt;
    }
}
