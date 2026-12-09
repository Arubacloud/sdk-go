package aruba

type Client interface {
	FromAudit() AuditClient
	FromCompute() ComputeClient
	FromContainer() ContainerClient
	FromContainerV2() ContainerV2Client
	FromDatabaseV2() DatabaseV2Client
	FromComputeV2() ComputeV2Client
	FromDatabase() DatabaseClient
	FromMetric() MetricClient
	FromNetwork() NetworkClient
	FromNetworkV2() NetworkV2Client
	FromProject() ProjectClient
	FromSchedule() ScheduleClient
	FromSecurity() SecurityClient
	FromStorage() StorageClient
}

type clientImpl struct {
	auditClient       AuditClient
	computeClient     ComputeClient
	containerClient   ContainerClient
	containerV2Client ContainerV2Client
	databaseClient    DatabaseClient
	databaseV2Client  DatabaseV2Client
	computeV2Client   ComputeV2Client
	metricsClient     MetricClient
	networkClient     NetworkClient
	networkV2Client   NetworkV2Client
	projectClient     ProjectClient
	scheduleClient    ScheduleClient
	securityClient    SecurityClient
	storageClient     StorageClient
}

var _ Client = (*clientImpl)(nil)

func (c *clientImpl) FromAudit() AuditClient {
	return c.auditClient
}
func (c *clientImpl) FromCompute() ComputeClient {
	return c.computeClient
}
func (c *clientImpl) FromContainer() ContainerClient {
	return c.containerClient
}
func (c *clientImpl) FromContainerV2() ContainerV2Client {
	return c.containerV2Client
}
func (c *clientImpl) FromComputeV2() ComputeV2Client {
	return c.computeV2Client
}

func (c *clientImpl) FromDatabaseV2() DatabaseV2Client {
	return c.databaseV2Client
}
func (c *clientImpl) FromDatabase() DatabaseClient {
	return c.databaseClient
}
func (c *clientImpl) FromMetric() MetricClient {
	return c.metricsClient
}
func (c *clientImpl) FromNetwork() NetworkClient {
	return c.networkClient
}
func (c *clientImpl) FromNetworkV2() NetworkV2Client {
	return c.networkV2Client
}
func (c *clientImpl) FromProject() ProjectClient {
	return c.projectClient
}
func (c *clientImpl) FromSchedule() ScheduleClient {
	return c.scheduleClient
}
func (c *clientImpl) FromSecurity() SecurityClient {
	return c.securityClient
}
func (c *clientImpl) FromStorage() StorageClient {
	return c.storageClient
}
