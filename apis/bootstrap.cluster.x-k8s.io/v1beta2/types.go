//go:generate go run -mod=mod sigs.k8s.io/controller-tools/cmd/controller-gen@v0.19.0 object paths=./...

package v1beta2

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	intstr "k8s.io/apimachinery/pkg/util/intstr"
)

const (
	ECDSAP256 ClusterConfigurationEncryptionAlgorithm = "ECDSA-P256"
	ECDSAP384 ClusterConfigurationEncryptionAlgorithm = "ECDSA-P384"
	RSA2048   ClusterConfigurationEncryptionAlgorithm = "RSA-2048"
	RSA3072   ClusterConfigurationEncryptionAlgorithm = "RSA-3072"
	RSA4096   ClusterConfigurationEncryptionAlgorithm = "RSA-4096"
)

const (
	ConfigSpecFormatCloudConfig ConfigSpecFormat = "cloud-config"
	ConfigSpecFormatIgnition    ConfigSpecFormat = "ignition"
)

const (
	Always       NodeRegistrationImagePullPolicy = "Always"
	IfNotPresent NodeRegistrationImagePullPolicy = "IfNotPresent"
	Never        NodeRegistrationImagePullPolicy = "Never"
)

const (
	Gpt PartitionTableType = "gpt"
	Mbr PartitionTableType = "mbr"
)

const (
	Base64     SpecFileEncoding = "base64"
	Gzip       SpecFileEncoding = "gzip"
	GzipBase64 SpecFileEncoding = "gzip+base64"
)

const (
	False   StatusConditionStatus = "False"
	True    StatusConditionStatus = "True"
	Unknown StatusConditionStatus = "Unknown"
)

type N1Condition struct {
	LastTransitionTime metav1.Time `json:"lastTransitionTime" yaml:"lastTransitionTime"`
	Message            *string     `json:"message,omitempty" yaml:"message,omitempty"`
	Reason             *string     `json:"reason,omitempty" yaml:"reason,omitempty"`
	Severity           *string     `json:"severity,omitempty" yaml:"severity,omitempty"`
	Status             string      `json:"status" yaml:"status"`
	Type               string      `json:"type" yaml:"type"`
}

type ApiServer struct {
	CertSANs     *[]string      `json:"certSANs,omitempty" yaml:"certSANs,omitempty"`
	ExtraArgs    *[]ExtraArg    `json:"extraArgs,omitempty" yaml:"extraArgs,omitempty"`
	ExtraEnvs    *[]ExtraEnv    `json:"extraEnvs,omitempty" yaml:"extraEnvs,omitempty"`
	ExtraVolumes *[]ExtraVolume `json:"extraVolumes,omitempty" yaml:"extraVolumes,omitempty"`
}

type AuthProvider struct {
	Config *map[string]string `json:"config,omitempty" yaml:"config,omitempty"`
	Name   string             `json:"name" yaml:"name"`
}

type Cluster struct {
	CertificateAuthorityData *[]byte `json:"certificateAuthorityData,omitempty" yaml:"certificateAuthorityData,omitempty"`
	InsecureSkipTLSVerify    *bool   `json:"insecureSkipTLSVerify,omitempty" yaml:"insecureSkipTLSVerify,omitempty"`
	ProxyURL                 *string `json:"proxyURL,omitempty" yaml:"proxyURL,omitempty"`
	Server                   *string `json:"server,omitempty" yaml:"server,omitempty"`
	TlsServerName            *string `json:"tlsServerName,omitempty" yaml:"tlsServerName,omitempty"`
}

type ClusterConfiguration struct {
	ApiServer                       *ApiServer                               `json:"apiServer,omitempty" yaml:"apiServer,omitempty"`
	CaCertificateValidityPeriodDays *int32                                   `json:"caCertificateValidityPeriodDays,omitempty" yaml:"caCertificateValidityPeriodDays,omitempty"`
	CertificateValidityPeriodDays   *int32                                   `json:"certificateValidityPeriodDays,omitempty" yaml:"certificateValidityPeriodDays,omitempty"`
	CertificatesDir                 *string                                  `json:"certificatesDir,omitempty" yaml:"certificatesDir,omitempty"`
	ControlPlaneEndpoint            *string                                  `json:"controlPlaneEndpoint,omitempty" yaml:"controlPlaneEndpoint,omitempty"`
	ControllerManager               *ControllerManager                       `json:"controllerManager,omitempty" yaml:"controllerManager,omitempty"`
	Dns                             *Dns                                     `json:"dns,omitempty" yaml:"dns,omitempty"`
	EncryptionAlgorithm             *ClusterConfigurationEncryptionAlgorithm `json:"encryptionAlgorithm,omitempty" yaml:"encryptionAlgorithm,omitempty"`
	Etcd                            *Etcd                                    `json:"etcd,omitempty" yaml:"etcd,omitempty"`
	FeatureGates                    *map[string]bool                         `json:"featureGates,omitempty" yaml:"featureGates,omitempty"`
	ImageRepository                 *string                                  `json:"imageRepository,omitempty" yaml:"imageRepository,omitempty"`
	Scheduler                       *ControllerManager                       `json:"scheduler,omitempty" yaml:"scheduler,omitempty"`
}

type ClusterConfigurationEncryptionAlgorithm string

type ConfigMapKeyRef struct {
	Key      string  `json:"key" yaml:"key"`
	Name     *string `json:"name,omitempty" yaml:"name,omitempty"`
	Optional *bool   `json:"optional,omitempty" yaml:"optional,omitempty"`
}

type ConfigSpec struct {
	BootCommands         *[]string             `json:"bootCommands,omitempty" yaml:"bootCommands,omitempty"`
	ClusterConfiguration *ClusterConfiguration `json:"clusterConfiguration,omitempty" yaml:"clusterConfiguration,omitempty"`
	DiskSetup            *DiskSetup            `json:"diskSetup,omitempty" yaml:"diskSetup,omitempty"`
	Files                *[]SpecFile           `json:"files,omitempty" yaml:"files,omitempty"`
	Format               *ConfigSpecFormat     `json:"format,omitempty" yaml:"format,omitempty"`
	Ignition             *Ignition             `json:"ignition,omitempty" yaml:"ignition,omitempty"`
	InitConfiguration    *InitConfiguration    `json:"initConfiguration,omitempty" yaml:"initConfiguration,omitempty"`
	JoinConfiguration    *JoinConfiguration    `json:"joinConfiguration,omitempty" yaml:"joinConfiguration,omitempty"`
	Mounts               *[][]string           `json:"mounts,omitempty" yaml:"mounts,omitempty"`
	Ntp                  *Ntp                  `json:"ntp,omitempty" yaml:"ntp,omitempty"`
	PostKubeadmCommands  *[]string             `json:"postKubeadmCommands,omitempty" yaml:"postKubeadmCommands,omitempty"`
	PreKubeadmCommands   *[]string             `json:"preKubeadmCommands,omitempty" yaml:"preKubeadmCommands,omitempty"`
	Users                *[]SpecUser           `json:"users,omitempty" yaml:"users,omitempty"`
	Verbosity            *int32                `json:"verbosity,omitempty" yaml:"verbosity,omitempty"`
}

type ConfigSpecFormat string

type ConfigUser struct {
	AuthProvider *AuthProvider `json:"authProvider,omitempty" yaml:"authProvider,omitempty"`
	Exec         *Exec         `json:"exec,omitempty" yaml:"exec,omitempty"`
}

type ConfigurationBootstrapToken struct {
	Description *string      `json:"description,omitempty" yaml:"description,omitempty"`
	Expires     *metav1.Time `json:"expires,omitempty" yaml:"expires,omitempty"`
	Groups      *[]string    `json:"groups,omitempty" yaml:"groups,omitempty"`
	Token       string       `json:"token" yaml:"token"`
	TtlSeconds  *int32       `json:"ttlSeconds,omitempty" yaml:"ttlSeconds,omitempty"`
	Usages      *[]string    `json:"usages,omitempty" yaml:"usages,omitempty"`
}

type ContainerLinuxConfig struct {
	AdditionalConfig *string `json:"additionalConfig,omitempty" yaml:"additionalConfig,omitempty"`
	Strict           *bool   `json:"strict,omitempty" yaml:"strict,omitempty"`
}

type ContentFrom struct {
	Secret Secret `json:"secret" yaml:"secret"`
}

type ControlPlane struct {
	LocalAPIEndpoint *LocalAPIEndpoint `json:"localAPIEndpoint,omitempty" yaml:"localAPIEndpoint,omitempty"`
}

type ControllerManager struct {
	ExtraArgs    *[]ExtraArg    `json:"extraArgs,omitempty" yaml:"extraArgs,omitempty"`
	ExtraEnvs    *[]ExtraEnv    `json:"extraEnvs,omitempty" yaml:"extraEnvs,omitempty"`
	ExtraVolumes *[]ExtraVolume `json:"extraVolumes,omitempty" yaml:"extraVolumes,omitempty"`
}

type Deprecated struct {
	V1beta1 *V1beta1 `json:"v1beta1,omitempty" yaml:"v1beta1,omitempty"`
}

type Discovery struct {
	BootstrapToken    *DiscoveryBootstrapToken `json:"bootstrapToken,omitempty" yaml:"bootstrapToken,omitempty"`
	File              *DiscoveryFile           `json:"file,omitempty" yaml:"file,omitempty"`
	TlsBootstrapToken *string                  `json:"tlsBootstrapToken,omitempty" yaml:"tlsBootstrapToken,omitempty"`
}

type DiscoveryBootstrapToken struct {
	ApiServerEndpoint        *string   `json:"apiServerEndpoint,omitempty" yaml:"apiServerEndpoint,omitempty"`
	CaCertHashes             *[]string `json:"caCertHashes,omitempty" yaml:"caCertHashes,omitempty"`
	Token                    *string   `json:"token,omitempty" yaml:"token,omitempty"`
	UnsafeSkipCAVerification *bool     `json:"unsafeSkipCAVerification,omitempty" yaml:"unsafeSkipCAVerification,omitempty"`
}

type DiscoveryFile struct {
	KubeConfig     *KubeConfig `json:"kubeConfig,omitempty" yaml:"kubeConfig,omitempty"`
	KubeConfigPath string      `json:"kubeConfigPath" yaml:"kubeConfigPath"`
}

type DiskSetup struct {
	Filesystems *[]Filesystem `json:"filesystems,omitempty" yaml:"filesystems,omitempty"`
	Partitions  *[]Partition  `json:"partitions,omitempty" yaml:"partitions,omitempty"`
}

type Divisor = intstr.IntOrString

type Dns struct {
	ImageRepository *string `json:"imageRepository,omitempty" yaml:"imageRepository,omitempty"`
	ImageTag        *string `json:"imageTag,omitempty" yaml:"imageTag,omitempty"`
}

type Env struct {
	Name  string `json:"name" yaml:"name"`
	Value string `json:"value" yaml:"value"`
}

type Etcd struct {
	External *External `json:"external,omitempty" yaml:"external,omitempty"`
	Local    *Local    `json:"local,omitempty" yaml:"local,omitempty"`
}

type Exec struct {
	ApiVersion         *string   `json:"apiVersion,omitempty" yaml:"apiVersion,omitempty"`
	Args               *[]string `json:"args,omitempty" yaml:"args,omitempty"`
	Command            string    `json:"command" yaml:"command"`
	Env                *[]Env    `json:"env,omitempty" yaml:"env,omitempty"`
	ProvideClusterInfo *bool     `json:"provideClusterInfo,omitempty" yaml:"provideClusterInfo,omitempty"`
}

type External struct {
	CaFile    string   `json:"caFile" yaml:"caFile"`
	CertFile  string   `json:"certFile" yaml:"certFile"`
	Endpoints []string `json:"endpoints" yaml:"endpoints"`
	KeyFile   string   `json:"keyFile" yaml:"keyFile"`
}

type ExtraArg struct {
	Name  string `json:"name" yaml:"name"`
	Value string `json:"value" yaml:"value"`
}

type ExtraEnv struct {
	Name      string     `json:"name" yaml:"name"`
	Value     *string    `json:"value,omitempty" yaml:"value,omitempty"`
	ValueFrom *ValueFrom `json:"valueFrom,omitempty" yaml:"valueFrom,omitempty"`
}

type ExtraVolume struct {
	HostPath  string  `json:"hostPath" yaml:"hostPath"`
	MountPath string  `json:"mountPath" yaml:"mountPath"`
	Name      string  `json:"name" yaml:"name"`
	PathType  *string `json:"pathType,omitempty" yaml:"pathType,omitempty"`
	ReadOnly  *bool   `json:"readOnly,omitempty" yaml:"readOnly,omitempty"`
}

type FieldRef struct {
	ApiVersion *string `json:"apiVersion,omitempty" yaml:"apiVersion,omitempty"`
	FieldPath  string  `json:"fieldPath" yaml:"fieldPath"`
}

type FileKeyRef struct {
	Key        string `json:"key" yaml:"key"`
	Optional   *bool  `json:"optional,omitempty" yaml:"optional,omitempty"`
	Path       string `json:"path" yaml:"path"`
	VolumeName string `json:"volumeName" yaml:"volumeName"`
}

type Filesystem struct {
	Device     string    `json:"device" yaml:"device"`
	ExtraOpts  *[]string `json:"extraOpts,omitempty" yaml:"extraOpts,omitempty"`
	Filesystem string    `json:"filesystem" yaml:"filesystem"`
	Label      *string   `json:"label,omitempty" yaml:"label,omitempty"`
	Overwrite  *bool     `json:"overwrite,omitempty" yaml:"overwrite,omitempty"`
	Partition  *string   `json:"partition,omitempty" yaml:"partition,omitempty"`
	ReplaceFS  *string   `json:"replaceFS,omitempty" yaml:"replaceFS,omitempty"`
}

type Ignition struct {
	ContainerLinuxConfig *ContainerLinuxConfig `json:"containerLinuxConfig,omitempty" yaml:"containerLinuxConfig,omitempty"`
}

type InitConfiguration struct {
	BootstrapTokens  *[]ConfigurationBootstrapToken `json:"bootstrapTokens,omitempty" yaml:"bootstrapTokens,omitempty"`
	LocalAPIEndpoint *LocalAPIEndpoint              `json:"localAPIEndpoint,omitempty" yaml:"localAPIEndpoint,omitempty"`
	NodeRegistration *NodeRegistration              `json:"nodeRegistration,omitempty" yaml:"nodeRegistration,omitempty"`
	Patches          *Patches                       `json:"patches,omitempty" yaml:"patches,omitempty"`
	SkipPhases       *[]string                      `json:"skipPhases,omitempty" yaml:"skipPhases,omitempty"`
	Timeouts         *Timeouts                      `json:"timeouts,omitempty" yaml:"timeouts,omitempty"`
}

type Initialization struct {
	DataSecretCreated *bool `json:"dataSecretCreated,omitempty" yaml:"dataSecretCreated,omitempty"`
}

type JoinConfiguration struct {
	CaCertPath       *string           `json:"caCertPath,omitempty" yaml:"caCertPath,omitempty"`
	ControlPlane     *ControlPlane     `json:"controlPlane,omitempty" yaml:"controlPlane,omitempty"`
	Discovery        *Discovery        `json:"discovery,omitempty" yaml:"discovery,omitempty"`
	NodeRegistration *NodeRegistration `json:"nodeRegistration,omitempty" yaml:"nodeRegistration,omitempty"`
	Patches          *Patches          `json:"patches,omitempty" yaml:"patches,omitempty"`
	SkipPhases       *[]string         `json:"skipPhases,omitempty" yaml:"skipPhases,omitempty"`
	Timeouts         *Timeouts         `json:"timeouts,omitempty" yaml:"timeouts,omitempty"`
}

type KubeConfig struct {
	Cluster *Cluster   `json:"cluster,omitempty" yaml:"cluster,omitempty"`
	User    ConfigUser `json:"user" yaml:"user"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +genclient
type KubeadmConfig struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              *ConfigSpec `json:"spec,omitempty" yaml:"spec,omitempty"`
	Status            *Status     `json:"status,omitempty" yaml:"status,omitempty"`
}

// +kubebuilder:object:root=true
type KubeadmConfigList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           *[]KubeadmConfig `json:"items,omitempty" yaml:"items,omitempty"`
}

// +kubebuilder:object:root=true
// +genclient
type KubeadmConfigTemplate struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              *TemplateSpec `json:"spec,omitempty" yaml:"spec,omitempty"`
}

// +kubebuilder:object:root=true
type KubeadmConfigTemplateList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           *[]KubeadmConfigTemplate `json:"items,omitempty" yaml:"items,omitempty"`
}

type Local struct {
	DataDir         *string     `json:"dataDir,omitempty" yaml:"dataDir,omitempty"`
	ExtraArgs       *[]ExtraArg `json:"extraArgs,omitempty" yaml:"extraArgs,omitempty"`
	ExtraEnvs       *[]ExtraEnv `json:"extraEnvs,omitempty" yaml:"extraEnvs,omitempty"`
	ImageRepository *string     `json:"imageRepository,omitempty" yaml:"imageRepository,omitempty"`
	ImageTag        *string     `json:"imageTag,omitempty" yaml:"imageTag,omitempty"`
	PeerCertSANs    *[]string   `json:"peerCertSANs,omitempty" yaml:"peerCertSANs,omitempty"`
	ServerCertSANs  *[]string   `json:"serverCertSANs,omitempty" yaml:"serverCertSANs,omitempty"`
}

type LocalAPIEndpoint struct {
	AdvertiseAddress *string `json:"advertiseAddress,omitempty" yaml:"advertiseAddress,omitempty"`
	BindPort         *int32  `json:"bindPort,omitempty" yaml:"bindPort,omitempty"`
}

type Metadata struct {
	Annotations *map[string]string `json:"annotations,omitempty" yaml:"annotations,omitempty"`
	Labels      *map[string]string `json:"labels,omitempty" yaml:"labels,omitempty"`
}

type NodeRegistration struct {
	CriSocket             *string                          `json:"criSocket,omitempty" yaml:"criSocket,omitempty"`
	IgnorePreflightErrors *[]string                        `json:"ignorePreflightErrors,omitempty" yaml:"ignorePreflightErrors,omitempty"`
	ImagePullPolicy       *NodeRegistrationImagePullPolicy `json:"imagePullPolicy,omitempty" yaml:"imagePullPolicy,omitempty"`
	ImagePullSerial       *bool                            `json:"imagePullSerial,omitempty" yaml:"imagePullSerial,omitempty"`
	KubeletExtraArgs      *[]ExtraArg                      `json:"kubeletExtraArgs,omitempty" yaml:"kubeletExtraArgs,omitempty"`
	Name                  *string                          `json:"name,omitempty" yaml:"name,omitempty"`
	Taints                *[]Taint                         `json:"taints,omitempty" yaml:"taints,omitempty"`
}

type NodeRegistrationImagePullPolicy string

type Ntp struct {
	Enabled *bool     `json:"enabled,omitempty" yaml:"enabled,omitempty"`
	Servers *[]string `json:"servers,omitempty" yaml:"servers,omitempty"`
}

type Partition struct {
	Device    string              `json:"device" yaml:"device"`
	Layout    bool                `json:"layout" yaml:"layout"`
	Overwrite *bool               `json:"overwrite,omitempty" yaml:"overwrite,omitempty"`
	TableType *PartitionTableType `json:"tableType,omitempty" yaml:"tableType,omitempty"`
}

type PartitionTableType string

type Patches struct {
	Directory *string `json:"directory,omitempty" yaml:"directory,omitempty"`
}

type ResourceFieldRef struct {
	ContainerName *string  `json:"containerName,omitempty" yaml:"containerName,omitempty"`
	Divisor       *Divisor `json:"divisor,omitempty" yaml:"divisor,omitempty"`
	Resource      string   `json:"resource" yaml:"resource"`
}

type Secret struct {
	Key  string `json:"key" yaml:"key"`
	Name string `json:"name" yaml:"name"`
}

type SpecFile struct {
	Append      *bool             `json:"append,omitempty" yaml:"append,omitempty"`
	Content     *string           `json:"content,omitempty" yaml:"content,omitempty"`
	ContentFrom *ContentFrom      `json:"contentFrom,omitempty" yaml:"contentFrom,omitempty"`
	Encoding    *SpecFileEncoding `json:"encoding,omitempty" yaml:"encoding,omitempty"`
	Owner       *string           `json:"owner,omitempty" yaml:"owner,omitempty"`
	Path        string            `json:"path" yaml:"path"`
	Permissions *string           `json:"permissions,omitempty" yaml:"permissions,omitempty"`
}

type SpecFileEncoding string

type SpecUser struct {
	Gecos             *string      `json:"gecos,omitempty" yaml:"gecos,omitempty"`
	Groups            *string      `json:"groups,omitempty" yaml:"groups,omitempty"`
	HomeDir           *string      `json:"homeDir,omitempty" yaml:"homeDir,omitempty"`
	Inactive          *bool        `json:"inactive,omitempty" yaml:"inactive,omitempty"`
	LockPassword      *bool        `json:"lockPassword,omitempty" yaml:"lockPassword,omitempty"`
	Name              string       `json:"name" yaml:"name"`
	Passwd            *string      `json:"passwd,omitempty" yaml:"passwd,omitempty"`
	PasswdFrom        *ContentFrom `json:"passwdFrom,omitempty" yaml:"passwdFrom,omitempty"`
	PrimaryGroup      *string      `json:"primaryGroup,omitempty" yaml:"primaryGroup,omitempty"`
	Shell             *string      `json:"shell,omitempty" yaml:"shell,omitempty"`
	SshAuthorizedKeys *[]string    `json:"sshAuthorizedKeys,omitempty" yaml:"sshAuthorizedKeys,omitempty"`
	Sudo              *string      `json:"sudo,omitempty" yaml:"sudo,omitempty"`
}

type Status struct {
	Conditions         *[]StatusCondition `json:"conditions,omitempty" yaml:"conditions,omitempty"`
	DataSecretName     *string            `json:"dataSecretName,omitempty" yaml:"dataSecretName,omitempty"`
	Deprecated         *Deprecated        `json:"deprecated,omitempty" yaml:"deprecated,omitempty"`
	Initialization     *Initialization    `json:"initialization,omitempty" yaml:"initialization,omitempty"`
	ObservedGeneration *int64             `json:"observedGeneration,omitempty" yaml:"observedGeneration,omitempty"`
}

type StatusCondition struct {
	LastTransitionTime metav1.Time           `json:"lastTransitionTime" yaml:"lastTransitionTime"`
	Message            string                `json:"message" yaml:"message"`
	ObservedGeneration *int64                `json:"observedGeneration,omitempty" yaml:"observedGeneration,omitempty"`
	Reason             string                `json:"reason" yaml:"reason"`
	Status             StatusConditionStatus `json:"status" yaml:"status"`
	Type               string                `json:"type" yaml:"type"`
}

type StatusConditionStatus string

type Taint struct {
	Effect    string       `json:"effect" yaml:"effect"`
	Key       string       `json:"key" yaml:"key"`
	TimeAdded *metav1.Time `json:"timeAdded,omitempty" yaml:"timeAdded,omitempty"`
	Value     *string      `json:"value,omitempty" yaml:"value,omitempty"`
}

type Template struct {
	Metadata *Metadata   `json:"metadata,omitempty" yaml:"metadata,omitempty"`
	Spec     *ConfigSpec `json:"spec,omitempty" yaml:"spec,omitempty"`
}

type TemplateSpec struct {
	Template Template `json:"template" yaml:"template"`
}

type Timeouts struct {
	ControlPlaneComponentHealthCheckSeconds *int32 `json:"controlPlaneComponentHealthCheckSeconds,omitempty" yaml:"controlPlaneComponentHealthCheckSeconds,omitempty"`
	DiscoverySeconds                        *int32 `json:"discoverySeconds,omitempty" yaml:"discoverySeconds,omitempty"`
	EtcdAPICallSeconds                      *int32 `json:"etcdAPICallSeconds,omitempty" yaml:"etcdAPICallSeconds,omitempty"`
	KubeletHealthCheckSeconds               *int32 `json:"kubeletHealthCheckSeconds,omitempty" yaml:"kubeletHealthCheckSeconds,omitempty"`
	KubernetesAPICallSeconds                *int32 `json:"kubernetesAPICallSeconds,omitempty" yaml:"kubernetesAPICallSeconds,omitempty"`
	TlsBootstrapSeconds                     *int32 `json:"tlsBootstrapSeconds,omitempty" yaml:"tlsBootstrapSeconds,omitempty"`
}

type V1beta1 struct {
	Conditions     *[]N1Condition `json:"conditions,omitempty" yaml:"conditions,omitempty"`
	FailureMessage *string        `json:"failureMessage,omitempty" yaml:"failureMessage,omitempty"`
	FailureReason  *string        `json:"failureReason,omitempty" yaml:"failureReason,omitempty"`
}

type ValueFrom struct {
	ConfigMapKeyRef  *ConfigMapKeyRef  `json:"configMapKeyRef,omitempty" yaml:"configMapKeyRef,omitempty"`
	FieldRef         *FieldRef         `json:"fieldRef,omitempty" yaml:"fieldRef,omitempty"`
	FileKeyRef       *FileKeyRef       `json:"fileKeyRef,omitempty" yaml:"fileKeyRef,omitempty"`
	ResourceFieldRef *ResourceFieldRef `json:"resourceFieldRef,omitempty" yaml:"resourceFieldRef,omitempty"`
	SecretKeyRef     *ConfigMapKeyRef  `json:"secretKeyRef,omitempty" yaml:"secretKeyRef,omitempty"`
}
