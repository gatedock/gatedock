<?php
/**
 * Test-only SimpleSAMLphp auth sources for GateDock Playwright E2E.
 * Dummy passwords and attributes are scoped to e2e/ and must never be reused
 * in production IdP deployments.
 */
$config = array(
    'admin' => array(
        'core:AdminPassword',
    ),

    'example-userpass' => array(
        'exampleauth:UserPass',
        'samluser:samlpass' => array(
            'uid' => array('saml-user-1'),
            'eduPersonPrincipalName' => array('samluser@example.com'),
            'mail' => array('samluser@example.com'),
            'email' => 'samluser@example.com',
            'displayName' => array('SAML User'),
            'eduPersonAffiliation' => array('staff'),
            'isMemberOf' => array('staff'),
        ),
        'user1:user1pass' => array(
            'uid' => array('1'),
            'eduPersonAffiliation' => array('group1'),
            'email' => 'user1@example.com',
        ),
        'user2:user2pass' => array(
            'uid' => array('2'),
            'eduPersonAffiliation' => array('group2'),
            'email' => 'user2@example.com',
        ),
    ),
);
