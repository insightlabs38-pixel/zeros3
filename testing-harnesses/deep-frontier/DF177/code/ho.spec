openstack|~|^\S+ (?P<time>\S+ \S+) \d+ \w+ \S+ \[(?P<series>req-\S+|)|~||~||~||~|ho/openstack.log
zookeeper|~|^(?P<time>\S+ \S+) - \w+ +\[(?:.*:)?(?P<series>\w+)@\d+\]|~||~||~||~|ho/xZookeeper/Zookeeper.log
health|~|^(?P<time>\d{8}-\d+:\d+:\d+):\d+\|(?P<series>[^|]*)|~||~||~|20060102-15:4:5|~|ho/xHealthApp/HealthApp.log
events|~||~|created_at|~|actor.login|~||~|ho/events.json
ghcn|~|^(?P<series>[^,]*),(?P<time>\d{8}),|~||~||~|20060102|~|ho/ghcn
nabmix|~|^(?P<time>[^,]*),(?P<series>[^,]*),|~||~||~||~|ho/nabmix.csv
shuffled|~|^(?P<time>\S+ \S+) - \w+ +\[(?:.*:)?(?P<series>\w+)@\d+\]|~||~||~||~|ho/shuffled.log
