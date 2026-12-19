# language: en
Feature: Promedios y desviaciones

  Scenario: Cálculo de promedios
    Given los datos X = [1, 2, 3, 4] y Y = [3, 5, 6, 10]
    When el sistema calcula los promedios
    Then X̄ es 2.5
    And Ȳ es 6.0

  Scenario: Tabla de diferencias
    Given X̄ = 2.5 y Ȳ = 6.0
    When el sistema genera la tabla de desviaciones
    Then la suma Sxy es 11
    And la suma Sxx es 5
