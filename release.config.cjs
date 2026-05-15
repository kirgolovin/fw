/**
 * @type {import('semantic-release').GlobalConfig}
 */
module.exports = {
    branches: ['main', 'master'],
    plugins: [
        [
            "@semantic-release/commit-analyzer",
            {
                "preset": "conventionalcommits"
            }
        ],
        '@semantic-release/git'
    ],
};
