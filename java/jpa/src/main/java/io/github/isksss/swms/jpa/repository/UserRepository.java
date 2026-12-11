package io.github.isksss.swms.jpa.repository;

import java.util.List;
import java.util.Optional;

import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;

import io.github.isksss.swms.jpa.entity.UserEntity;

public interface UserRepository extends JpaRepository<UserEntity, Long> {

    Optional<UserEntity> findByLoginId(String loginId);

    @Query("select uw.warehouseId from UserWarehouse uw where uw.userId = :userId order by uw.warehouseId")
    List<Long> findWarehouseIds(@Param("userId") long userId);
}
