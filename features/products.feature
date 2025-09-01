Feature: Product API
  Scenario: List empty products
    When hago un GET a "/products"
    Then el status code de la respuesta debería ser 200
    And el JSON de la respuesta debería contener una lista con 0 elementos

  Scenario: Create and retrieve a product
    When hago un POST a "/products" con el cuerpo:
      """
      {"name":"Widget","price":9.99}
      """
    Then el status code de la respuesta debería ser 201
    And el JSON de la respuesta debería contener:
      """
      {"id":1,"name":"Widget","price":9.99}
      """
    When hago un GET a "/products/1"
    Then el status code de la respuesta debería ser 200
    And el JSON de la respuesta debería contener:
      """
      {"id":1,"name":"Widget","price":9.99}
      """

  Scenario: Update and delete a product
    Given un producto con id 5 ya existe con el nombre "Foo" y precio 2.50
    When hago un PUT a "/products/5" con el cuerpo:
      """
      {"name":"Bar","price":5.25}
      """
    Then el status code de la respuesta debería ser 200
    And el JSON de la respuesta debería contener:
      """
      {"id":5,"name":"Bar","price":5.25}
      """
    When hago un DELETE a "/products/5"
    Then el status code de la respuesta debería ser 204
    And el cuerpo de la respuesta debería estar vacío
