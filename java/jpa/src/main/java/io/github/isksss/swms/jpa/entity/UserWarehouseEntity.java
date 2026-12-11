package io.github.isksss.swms.jpa.entity;

import java.io.Serializable;
import java.util.Objects;

import jakarta.persistence.Column;
import jakarta.persistence.Entity;
import jakarta.persistence.Id;
import jakarta.persistence.IdClass;
import jakarta.persistence.Table;

/** 主キーは (user_id, warehouse_id) の複合キー。 */
@Entity(name = "UserWarehouse")
@Table(name = "user_warehouses")
@IdClass(UserWarehouseEntity.Key.class)
public class UserWarehouseEntity {

    @Id
    @Column(name = "user_id")
    private long userId;

    @Id
    @Column(name = "warehouse_id")
    private long warehouseId;

    protected UserWarehouseEntity() {
    }

    public long getUserId() {
        return userId;
    }

    public long getWarehouseId() {
        return warehouseId;
    }

    /** 複合キー（{@code @IdClass}）。 */
    public static class Key implements Serializable {
        private long userId;
        private long warehouseId;

        public Key() {
        }

        @Override
        public boolean equals(Object o) {
            return o instanceof Key k && k.userId == userId && k.warehouseId == warehouseId;
        }

        @Override
        public int hashCode() {
            return Objects.hash(userId, warehouseId);
        }
    }
}
