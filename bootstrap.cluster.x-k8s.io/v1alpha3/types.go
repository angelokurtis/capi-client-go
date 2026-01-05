//go:generate go run -mod=mod sigs.k8s.io/controller-tools/cmd/controller-gen@v0.19.0 object paths=./...

package v1alpha3

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const (
	CloudConfig ConfigSpecFormat = "cloud-config"
)

const (
	Base64     SpecFileEncoding = "base64"
	Gzip       SpecFileEncoding = "gzip"
	GzipBase64 SpecFileEncoding = "gzip+base64"
)

type ApiServer struct {
	CertSANs               *[]string          `json:"certSANs,omitempty" yaml:"certSANs,omitempty"`
	ExtraArgs              *map[string]string `json:"extraArgs,omitempty" yaml:"extraArgs,omitempty"`
	ExtraVolumes           *[]ExtraVolume     `json:"extraVolumes,omitempty" yaml:"extraVolumes,omitempty"`
	TimeoutForControlPlane *string            `json:"timeoutForControlPlane,omitempty" yaml:"timeoutForControlPlane,omitempty"`
}

type ClusterConfiguration struct {
	ApiServer            *ApiServer         `json:"apiServer,omitempty" yaml:"apiServer,omitempty"`
	ApiVersion           *string            `json:"apiVersion,omitempty" yaml:"apiVersion,omitempty"`
	CertificatesDir      *string            `json:"certificatesDir,omitempty" yaml:"certificatesDir,omitempty"`
	ClusterName          *string            `json:"clusterName,omitempty" yaml:"clusterName,omitempty"`
	ControlPlaneEndpoint *string            `json:"controlPlaneEndpoint,omitempty" yaml:"controlPlaneEndpoint,omitempty"`
	ControllerManager    *ControllerManager `json:"controllerManager,omitempty" yaml:"controllerManager,omitempty"`
	Dns                  *Dns               `json:"dns,omitempty" yaml:"dns,omitempty"`
	Etcd                 *Etcd              `json:"etcd,omitempty" yaml:"etcd,omitempty"`
	FeatureGates         *map[string]bool   `json:"featureGates,omitempty" yaml:"featureGates,omitempty"`
	ImageRepository      *string            `json:"imageRepository,omitempty" yaml:"imageRepository,omitempty"`
	Kind                 *string            `json:"kind,omitempty" yaml:"kind,omitempty"`
	KubernetesVersion    *string            `json:"kubernetesVersion,omitempty" yaml:"kubernetesVersion,omitempty"`
	Networking           *Networking        `json:"networking,omitempty" yaml:"networking,omitempty"`
	Scheduler            *ControllerManager `json:"scheduler,omitempty" yaml:"scheduler,omitempty"`
	UseHyperKubeImage    *bool              `json:"useHyperKubeImage,omitempty" yaml:"useHyperKubeImage,omitempty"`
}

type Condition struct {
	LastTransitionTime *metav1.Time `json:"lastTransitionTime,omitempty" yaml:"lastTransitionTime,omitempty"`
	Message            *string      `json:"message,omitempty" yaml:"message,omitempty"`
	Reason             *string      `json:"reason,omitempty" yaml:"reason,omitempty"`
	Severity           *string      `json:"severity,omitempty" yaml:"severity,omitempty"`
	Status             string       `json:"status" yaml:"status"`
	Type               string       `json:"type" yaml:"type"`
}

type ConfigSpec struct {
	ClusterConfiguration     *ClusterConfiguration `json:"clusterConfiguration,omitempty" yaml:"clusterConfiguration,omitempty"`
	DiskSetup                *DiskSetup            `json:"diskSetup,omitempty" yaml:"diskSetup,omitempty"`
	Files                    *[]SpecFile           `json:"files,omitempty" yaml:"files,omitempty"`
	Format                   *ConfigSpecFormat     `json:"format,omitempty" yaml:"format,omitempty"`
	InitConfiguration        *InitConfiguration    `json:"initConfiguration,omitempty" yaml:"initConfiguration,omitempty"`
	JoinConfiguration        *JoinConfiguration    `json:"joinConfiguration,omitempty" yaml:"joinConfiguration,omitempty"`
	Mounts                   *[][]string           `json:"mounts,omitempty" yaml:"mounts,omitempty"`
	Ntp                      *Ntp                  `json:"ntp,omitempty" yaml:"ntp,omitempty"`
	PostKubeadmCommands      *[]string             `json:"postKubeadmCommands,omitempty" yaml:"postKubeadmCommands,omitempty"`
	PreKubeadmCommands       *[]string             `json:"preKubeadmCommands,omitempty" yaml:"preKubeadmCommands,omitempty"`
	UseExperimentalRetryJoin *bool                 `json:"useExperimentalRetryJoin,omitempty" yaml:"useExperimentalRetryJoin,omitempty"`
	Users                    *[]User               `json:"users,omitempty" yaml:"users,omitempty"`
	Verbosity                *int32                `json:"verbosity,omitempty" yaml:"verbosity,omitempty"`
}

type ConfigSpecFormat string

type ConfigurationBootstrapToken struct {
	Description *string      `json:"description,omitempty" yaml:"description,omitempty"`
	Expires     *metav1.Time `json:"expires,omitempty" yaml:"expires,omitempty"`
	Groups      *[]string    `json:"groups,omitempty" yaml:"groups,omitempty"`
	Token       string       `json:"token" yaml:"token"`
	Ttl         *string      `json:"ttl,omitempty" yaml:"ttl,omitempty"`
	Usages      *[]string    `json:"usages,omitempty" yaml:"usages,omitempty"`
}

type ContentFrom struct {
	Secret Secret `json:"secret" yaml:"secret"`
}

type ControlPlane struct {
	LocalAPIEndpoint *LocalAPIEndpoint `json:"localAPIEndpoint,omitempty" yaml:"localAPIEndpoint,omitempty"`
}

type ControllerManager struct {
	ExtraArgs    *map[string]string `json:"extraArgs,omitempty" yaml:"extraArgs,omitempty"`
	ExtraVolumes *[]ExtraVolume     `json:"extraVolumes,omitempty" yaml:"extraVolumes,omitempty"`
}

type Discovery struct {
	BootstrapToken    *DiscoveryBootstrapToken `json:"bootstrapToken,omitempty" yaml:"bootstrapToken,omitempty"`
	File              *DiscoveryFile           `json:"file,omitempty" yaml:"file,omitempty"`
	Timeout           *string                  `json:"timeout,omitempty" yaml:"timeout,omitempty"`
	TlsBootstrapToken *string                  `json:"tlsBootstrapToken,omitempty" yaml:"tlsBootstrapToken,omitempty"`
}

type DiscoveryBootstrapToken struct {
	ApiServerEndpoint        *string   `json:"apiServerEndpoint,omitempty" yaml:"apiServerEndpoint,omitempty"`
	CaCertHashes             *[]string `json:"caCertHashes,omitempty" yaml:"caCertHashes,omitempty"`
	Token                    string    `json:"token" yaml:"token"`
	UnsafeSkipCAVerification bool      `json:"unsafeSkipCAVerification" yaml:"unsafeSkipCAVerification"`
}

type DiscoveryFile struct {
	KubeConfigPath string `json:"kubeConfigPath" yaml:"kubeConfigPath"`
}

type DiskSetup struct {
	Filesystems *[]Filesystem `json:"filesystems,omitempty" yaml:"filesystems,omitempty"`
	Partitions  *[]Partition  `json:"partitions,omitempty" yaml:"partitions,omitempty"`
}

type Dns struct {
	ImageRepository *string `json:"imageRepository,omitempty" yaml:"imageRepository,omitempty"`
	ImageTag        *string `json:"imageTag,omitempty" yaml:"imageTag,omitempty"`
	Type            *string `json:"type,omitempty" yaml:"type,omitempty"`
}

type Etcd struct {
	External *External `json:"external,omitempty" yaml:"external,omitempty"`
	Local    *Local    `json:"local,omitempty" yaml:"local,omitempty"`
}

type External struct {
	CaFile    string   `json:"caFile" yaml:"caFile"`
	CertFile  string   `json:"certFile" yaml:"certFile"`
	Endpoints []string `json:"endpoints" yaml:"endpoints"`
	KeyFile   string   `json:"keyFile" yaml:"keyFile"`
}

type ExtraVolume struct {
	HostPath  string  `json:"hostPath" yaml:"hostPath"`
	MountPath string  `json:"mountPath" yaml:"mountPath"`
	Name      string  `json:"name" yaml:"name"`
	PathType  *string `json:"pathType,omitempty" yaml:"pathType,omitempty"`
	ReadOnly  *bool   `json:"readOnly,omitempty" yaml:"readOnly,omitempty"`
}

type Filesystem struct {
	Device     string    `json:"device" yaml:"device"`
	ExtraOpts  *[]string `json:"extraOpts,omitempty" yaml:"extraOpts,omitempty"`
	Filesystem string    `json:"filesystem" yaml:"filesystem"`
	Label      string    `json:"label" yaml:"label"`
	Overwrite  *bool     `json:"overwrite,omitempty" yaml:"overwrite,omitempty"`
	Partition  *string   `json:"partition,omitempty" yaml:"partition,omitempty"`
	ReplaceFS  *string   `json:"replaceFS,omitempty" yaml:"replaceFS,omitempty"`
}

type InitConfiguration struct {
	ApiVersion       *string                        `json:"apiVersion,omitempty" yaml:"apiVersion,omitempty"`
	BootstrapTokens  *[]ConfigurationBootstrapToken `json:"bootstrapTokens,omitempty" yaml:"bootstrapTokens,omitempty"`
	Kind             *string                        `json:"kind,omitempty" yaml:"kind,omitempty"`
	LocalAPIEndpoint *LocalAPIEndpoint              `json:"localAPIEndpoint,omitempty" yaml:"localAPIEndpoint,omitempty"`
	NodeRegistration *NodeRegistration              `json:"nodeRegistration,omitempty" yaml:"nodeRegistration,omitempty"`
}

type JoinConfiguration struct {
	ApiVersion       *string           `json:"apiVersion,omitempty" yaml:"apiVersion,omitempty"`
	CaCertPath       *string           `json:"caCertPath,omitempty" yaml:"caCertPath,omitempty"`
	ControlPlane     *ControlPlane     `json:"controlPlane,omitempty" yaml:"controlPlane,omitempty"`
	Discovery        *Discovery        `json:"discovery,omitempty" yaml:"discovery,omitempty"`
	Kind             *string           `json:"kind,omitempty" yaml:"kind,omitempty"`
	NodeRegistration *NodeRegistration `json:"nodeRegistration,omitempty" yaml:"nodeRegistration,omitempty"`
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
	DataDir         *string            `json:"dataDir,omitempty" yaml:"dataDir,omitempty"`
	ExtraArgs       *map[string]string `json:"extraArgs,omitempty" yaml:"extraArgs,omitempty"`
	ImageRepository *string            `json:"imageRepository,omitempty" yaml:"imageRepository,omitempty"`
	ImageTag        *string            `json:"imageTag,omitempty" yaml:"imageTag,omitempty"`
	PeerCertSANs    *[]string          `json:"peerCertSANs,omitempty" yaml:"peerCertSANs,omitempty"`
	ServerCertSANs  *[]string          `json:"serverCertSANs,omitempty" yaml:"serverCertSANs,omitempty"`
}

type LocalAPIEndpoint struct {
	AdvertiseAddress string `json:"advertiseAddress" yaml:"advertiseAddress"`
	BindPort         int32  `json:"bindPort" yaml:"bindPort"`
}

type Networking struct {
	DnsDomain     *string `json:"dnsDomain,omitempty" yaml:"dnsDomain,omitempty"`
	PodSubnet     *string `json:"podSubnet,omitempty" yaml:"podSubnet,omitempty"`
	ServiceSubnet *string `json:"serviceSubnet,omitempty" yaml:"serviceSubnet,omitempty"`
}

type NodeRegistration struct {
	CriSocket        *string            `json:"criSocket,omitempty" yaml:"criSocket,omitempty"`
	KubeletExtraArgs *map[string]string `json:"kubeletExtraArgs,omitempty" yaml:"kubeletExtraArgs,omitempty"`
	Name             *string            `json:"name,omitempty" yaml:"name,omitempty"`
	Taints           *[]Taint           `json:"taints,omitempty" yaml:"taints,omitempty"`
}

type Ntp struct {
	Enabled *bool     `json:"enabled,omitempty" yaml:"enabled,omitempty"`
	Servers *[]string `json:"servers,omitempty" yaml:"servers,omitempty"`
}

type Partition struct {
	Device    string  `json:"device" yaml:"device"`
	Layout    bool    `json:"layout" yaml:"layout"`
	Overwrite *bool   `json:"overwrite,omitempty" yaml:"overwrite,omitempty"`
	TableType *string `json:"tableType,omitempty" yaml:"tableType,omitempty"`
}

type Secret struct {
	Key  string `json:"key" yaml:"key"`
	Name string `json:"name" yaml:"name"`
}

type SpecFile struct {
	Content     *string           `json:"content,omitempty" yaml:"content,omitempty"`
	ContentFrom *ContentFrom      `json:"contentFrom,omitempty" yaml:"contentFrom,omitempty"`
	Encoding    *SpecFileEncoding `json:"encoding,omitempty" yaml:"encoding,omitempty"`
	Owner       *string           `json:"owner,omitempty" yaml:"owner,omitempty"`
	Path        string            `json:"path" yaml:"path"`
	Permissions *string           `json:"permissions,omitempty" yaml:"permissions,omitempty"`
}

type SpecFileEncoding string

type Status struct {
	BootstrapData      *[]byte      `json:"bootstrapData,omitempty" yaml:"bootstrapData,omitempty"`
	Conditions         *[]Condition `json:"conditions,omitempty" yaml:"conditions,omitempty"`
	DataSecretName     *string      `json:"dataSecretName,omitempty" yaml:"dataSecretName,omitempty"`
	FailureMessage     *string      `json:"failureMessage,omitempty" yaml:"failureMessage,omitempty"`
	FailureReason      *string      `json:"failureReason,omitempty" yaml:"failureReason,omitempty"`
	ObservedGeneration *int64       `json:"observedGeneration,omitempty" yaml:"observedGeneration,omitempty"`
	Ready              *bool        `json:"ready,omitempty" yaml:"ready,omitempty"`
}

type Taint struct {
	Effect    string       `json:"effect" yaml:"effect"`
	Key       string       `json:"key" yaml:"key"`
	TimeAdded *metav1.Time `json:"timeAdded,omitempty" yaml:"timeAdded,omitempty"`
	Value     *string      `json:"value,omitempty" yaml:"value,omitempty"`
}

type Template struct {
	Spec *ConfigSpec `json:"spec,omitempty" yaml:"spec,omitempty"`
}

type TemplateSpec struct {
	Template Template `json:"template" yaml:"template"`
}

type User struct {
	Gecos             *string   `json:"gecos,omitempty" yaml:"gecos,omitempty"`
	Groups            *string   `json:"groups,omitempty" yaml:"groups,omitempty"`
	HomeDir           *string   `json:"homeDir,omitempty" yaml:"homeDir,omitempty"`
	Inactive          *bool     `json:"inactive,omitempty" yaml:"inactive,omitempty"`
	LockPassword      *bool     `json:"lockPassword,omitempty" yaml:"lockPassword,omitempty"`
	Name              string    `json:"name" yaml:"name"`
	Passwd            *string   `json:"passwd,omitempty" yaml:"passwd,omitempty"`
	PrimaryGroup      *string   `json:"primaryGroup,omitempty" yaml:"primaryGroup,omitempty"`
	Shell             *string   `json:"shell,omitempty" yaml:"shell,omitempty"`
	SshAuthorizedKeys *[]string `json:"sshAuthorizedKeys,omitempty" yaml:"sshAuthorizedKeys,omitempty"`
	Sudo              *string   `json:"sudo,omitempty" yaml:"sudo,omitempty"`
}
