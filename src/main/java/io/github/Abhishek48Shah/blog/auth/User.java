package io.github.Abhishek48Shah.blog.auth;

import java.time.OffsetDateTime;

import org.hibernate.annotations.UpdateTimestamp;
import org.hibernate.annotations.Audited.Table;

import jakarta.persistence.Column;
import jakarta.persistence.Entity;
import jakarta.persistence.EnumType;
import jakarta.persistence.Enumerated;
import jakarta.persistence.GeneratedValue;
import jakarta.persistence.Id;
import jakarta.persistence.GenerationType;

/**
 * User
 */
@Entity
@Table(name = "users")
public class User {
    public enum Role {
        USER,
        ADMIN,
    }

    @Id
    @GeneratedValue(strategy = GenerationType.IDENTITY)
    private Long id;
    @Column(nullable = false)
    private String username;
    @Column(nullable = false, unique = true)
    private String email;
    @Column(name = "password", nullable = false)
    private String hashedPassword;
    @Enumerated(EnumType.STRING)
    private Role role = Role.USER;
    @Column(name = "created_at", nullable = false, updatable = false)
    private OffsetDateTime createdAt;
    @UpdateTimestamp
    @Column(name = "updated_at")
    private OffsetDateTime updated_at;

    protected User() {

    }

    public User(String username, String email, String password) {
        this.username = username;
        this.email = email;
        this.hashedPassword = password;
    }
}
