# NATS JetStream as the bus

We use NATS JetStream (streams, KV, object store), not Kafka or a hosted queue. It's a single small binary, which suits a stack that must be fully hostable locally. Its hierarchical subjects with wildcards map directly onto our event grammar. Leaf nodes allow a hybrid local/cloud setup later. It has no Kafka-style partitions, so ordering per work item is handled by a lease per subject in the daemon, and by idempotency keys.
