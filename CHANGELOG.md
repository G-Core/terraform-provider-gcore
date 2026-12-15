# Changelog

## [2.0.0-rc.4](https://github.com/G-Core/terraform-provider-gcore/compare/v2.0.0-rc.3...v2.0.0-rc.4) (2026-12-15)


### ⚠ BREAKING CHANGES

* **cloud:** require project_id and region_id, drop the provider defaults
* **cloud:** remove the regional instances client
* **cloud:** move terraform bare metal servers to the global view API
* **cloud:** move terraform instances to the global view API
* **cloud:** add gcore_cloud_k8s_versions data source
* **streaming:** page directories, share item type, wrap update
* **cloud:** add dry_run to port update and delete
* **cdn:** remove deprecated service.enabled from gcore_cdn_client_config data source
* **cloud:** remove inline members from gcore_cloud_load_balancer_pool
* **terraform:** remove rules from the CDN resource
* **terraform:** remove rules from the CDN resource
* **cloud:** update cloud OpenAPI spec
* **cloud:** update cloud OpenAPI spec
* **cloud:** refresh listener fields and map global instance metrics
* **cloud:** move bare metal to the global view API
* **cloud:** move instances to the global view API
* **cloud:** add global view ports
* **cloud:** remove inline floating IPs from instances
* **sdk:** send nested query filters with brackets
* **cloud:** write servers_settings.user_data on gcore_cloud_gpu_virtual_cluster and gcore_cloud_gpu_baremetal_cluster as plain text. base64encode() is deprecated: existing configs keep working with a warning and plan no change. Plan output now shows user_data in clear text. On gcore_cloud_gpu_virtual_cluster, a user_data value that is unknown at plan time (for example built from another resource's attribute) now plans a replacement of the cluster.
* **terraform:** manage placement group membership on instances
* **cloud:** remove read-only noise fields from the terraform schemas
* **cloud:** remove read-only noise fields from the terraform schemas
* **streaming:** wrap directory create and get responses
* **fastedge:** page app logs on count instead of deprecated total_count
* **iam:** move users list and get to the v2 endpoints

### Features

* **cdn:** remove deprecated service.enabled from gcore_cdn_client_config data source ([4471d1c](https://github.com/G-Core/terraform-provider-gcore/commit/4471d1c98bbf5b539b34ce3b741fd506f6928c7f))
* **cloud:** add basic VM task types and tighten k8s cluster and quota response types ([1aa44c8](https://github.com/G-Core/terraform-provider-gcore/commit/1aa44c8a1ed51f670de4afd6f29ba94f109d49ee))
* **cloud:** add dry_run to port update and delete ([a305173](https://github.com/G-Core/terraform-provider-gcore/commit/a30517388ba00ccaf02468550d058485c54abbd0))
* **cloud:** add gcore_cloud_k8s_versions data source ([f967e1b](https://github.com/G-Core/terraform-provider-gcore/commit/f967e1b173ebff8538d416e140366fc30d4510f6))
* **cloud:** add global view ports ([89caa55](https://github.com/G-Core/terraform-provider-gcore/commit/89caa55830445a798c5ec45a7773a9adc18560d3))
* **cloud:** add global view pricing ([ed88550](https://github.com/G-Core/terraform-provider-gcore/commit/ed885509049af8f00f921a46fbe42bf6628a8710))
* **cloud:** add GPU pricing list endpoint ([ce1c05b](https://github.com/G-Core/terraform-provider-gcore/commit/ce1c05b034037ec717e8da3b052d4a0db62b5220))
* **cloud:** add instance rebuild functionality ([1fd3541](https://github.com/G-Core/terraform-provider-gcore/commit/1fd3541725bbf1b746ee7a1e4f843de7982bae36))
* **cloud:** add router price preview ([9126fa3](https://github.com/G-Core/terraform-provider-gcore/commit/9126fa3948912dcdbe5eaf76771f9187aa3ec3b7))
* **cloud:** add volume types list ([e87dec0](https://github.com/G-Core/terraform-provider-gcore/commit/e87dec0b7657ecdfb817eaf3c8f3594cba22a806))
* **cloud:** move bare metal to the global view API ([50ff9c9](https://github.com/G-Core/terraform-provider-gcore/commit/50ff9c9869d10f21169835959ae9da72258d9636))
* **cloud:** move instances to the global view API ([fff3ade](https://github.com/G-Core/terraform-provider-gcore/commit/fff3ade73941d6ca683f9c7a48d04d1a6ea212bc))
* **cloud:** move terraform bare metal servers to the global view API ([ac5ef23](https://github.com/G-Core/terraform-provider-gcore/commit/ac5ef230a9c500ca2bee9c957894cc6b890d1a97))
* **cloud:** move terraform instances to the global view API ([e5d0b0a](https://github.com/G-Core/terraform-provider-gcore/commit/e5d0b0a49f7cd037a5f8691bd214867f9f243bdf))
* **cloud:** plain-text user_data for GPU clusters ([56714be](https://github.com/G-Core/terraform-provider-gcore/commit/56714bef0755ffdad84d0bf8768c5b9cca8a98cd))
* **cloud:** refresh listener fields and map global instance metrics ([cc49549](https://github.com/G-Core/terraform-provider-gcore/commit/cc4954963236ce5764347c78609c3020cc442dc7))
* **cloud:** remove inline floating IPs from instances ([9b5b8f5](https://github.com/G-Core/terraform-provider-gcore/commit/9b5b8f58fd6bb3134ada18f6355b0b7ae59b2329))
* **cloud:** remove inline members from gcore_cloud_load_balancer_pool ([a1d4ac2](https://github.com/G-Core/terraform-provider-gcore/commit/a1d4ac2e7edfc0ab0afce95416396111e2c66aea))
* **cloud:** remove the regional instances client ([0292192](https://github.com/G-Core/terraform-provider-gcore/commit/029219281cba549d4019256cb1b4c2d23081e9a0))
* **cloud:** require project_id and region_id, drop the provider defaults ([815e693](https://github.com/G-Core/terraform-provider-gcore/commit/815e693044205ded93474e9d08d79272b6b9597a))
* **cloud:** restore DDoS filters and profile in bare metal server data sources ([ccf7533](https://github.com/G-Core/terraform-provider-gcore/commit/ccf75331fed5ff96952fabd7b0aa51eb110fe792))
* **cloud:** restore ddos_profile in load balancer data sources ([#236](https://github.com/G-Core/terraform-provider-gcore/issues/236)) ([54b7f29](https://github.com/G-Core/terraform-provider-gcore/commit/54b7f29a648e230d5a873f178b1806b89cb4ad7c))
* **cloud:** restore ddos_profile in the k8s cluster data source ([#237](https://github.com/G-Core/terraform-provider-gcore/issues/237)) ([c52e1c0](https://github.com/G-Core/terraform-provider-gcore/commit/c52e1c054bdb8e8d8b01fc5bb1acef9dd4d81df1))
* **cloud:** update cloud OpenAPI spec ([2d11e20](https://github.com/G-Core/terraform-provider-gcore/commit/2d11e20f81c3f03aa1330897e75f386b20a425c2))
* **cloud:** update cloud OpenAPI spec ([d64de3c](https://github.com/G-Core/terraform-provider-gcore/commit/d64de3ccdf5ab1f6f3da7996d34b92b47c79d11d))
* **cloud:** validate file share quotas at plan time ([502062b](https://github.com/G-Core/terraform-provider-gcore/commit/502062b89030ccc9069e00eca378f54906b5aed8))
* **dns:** add the gcore_dns_zone_dnssec resource and data source ([669f2e1](https://github.com/G-Core/terraform-provider-gcore/commit/669f2e15231e3b55e18c2026d375d9137dc6be30))
* **dns:** add the gcore_dns_zone_dnssec resource and data source ([2fd5616](https://github.com/G-Core/terraform-provider-gcore/commit/2fd56167487bdf44f391547710f546eaac039e75))
* **dns:** manage DNSSEC with the gcore_dns_zone_dnssec resource ([ab9c48f](https://github.com/G-Core/terraform-provider-gcore/commit/ab9c48f362d37faec2119e9e406c2c01e3568f6d))
* **iam:** add assign_default_policy to API token creation ([d03d5af](https://github.com/G-Core/terraform-provider-gcore/commit/d03d5affc2c3342b30da4b5a80504dc2923e97b3))
* **iam:** move users list and get to the v2 endpoints ([dc9e1e0](https://github.com/G-Core/terraform-provider-gcore/commit/dc9e1e07ee007730285a61042ec03e786cea987e))
* publish user skills as a Claude Code plugin ([25ff54c](https://github.com/G-Core/terraform-provider-gcore/commit/25ff54c77c6214d9e1979a47a82df11720ca8c14))
* **security:** add deprecated field to client profile template ([545835c](https://github.com/G-Core/terraform-provider-gcore/commit/545835c645092fdbe7811356a061f13b3ef48fac))
* **storage:** add the free allowance endpoint ([447f7fc](https://github.com/G-Core/terraform-provider-gcore/commit/447f7fc0c1b492420dfd6538eabcb856ad9f92e8))
* **streaming:** add hls_mpegts_cc_tag to streams ([c1b4e0c](https://github.com/G-Core/terraform-provider-gcore/commit/c1b4e0c5fd132475fcbd89024168c6cf7295cac0))
* **terraform:** private load balancer VIP via vip_network_id and vip_subnet_id ([80257ac](https://github.com/G-Core/terraform-provider-gcore/commit/80257acfa676bd4c276286ea9f88cc58e2c175f2))
* **waap:** add detailed security events endpoint ([b7e72d6](https://github.com/G-Core/terraform-provider-gcore/commit/b7e72d65aa4eb86b2119eb0635d21e2c05f894a9))
* **waap:** add paginated prebilling breakdown v2 endpoint ([c5b36d1](https://github.com/G-Core/terraform-provider-gcore/commit/c5b36d1fb2581f390e1b785c0cbcd68ae972b9f2))
* **waap:** add the gcore_waap_domain_api_discovery_settings Terraform resource ([52bc924](https://github.com/G-Core/terraform-provider-gcore/commit/52bc924d36b08980e75dfe6b8de6e13fbe787e9c))
* **waap:** add the gcore_waap_domain_settings Terraform resource ([c6f78a6](https://github.com/G-Core/terraform-provider-gcore/commit/c6f78a6f49159ea1b26c691313953d713a0108c8))


### Bug Fixes

* **cdn:** keep an empty edge cache value from state ([7ca1f4f](https://github.com/G-Core/terraform-provider-gcore/commit/7ca1f4f3ed32c0ca5ff80fb788742670f1b40e4f))
* **cdn:** make origin group proxy_next_upstream a set ([77824cd](https://github.com/G-Core/terraform-provider-gcore/commit/77824cdae7652cd39c4cd35519f0393a0540e08c))
* **cdn:** make the sni custom hostname optional ([4812774](https://github.com/G-Core/terraform-provider-gcore/commit/4812774e0593bd152390520e486d7ab7f9b633ac))
* **cdn:** read deleted on rule template refresh ([79e1f5a](https://github.com/G-Core/terraform-provider-gcore/commit/79e1f5a67d54f829cc9c559f465702b302fc0639))
* **cdn:** stop drift on CDN resource hidden headers ([0dcfd43](https://github.com/G-Core/terraform-provider-gcore/commit/0dcfd43dcb32df7f06d64db5c352fc03039ac28a))
* **cdn:** stop perpetual drift on unset rule and template options ([ebe3198](https://github.com/G-Core/terraform-provider-gcore/commit/ebe3198fc760bed846a67fec3c1a10fff852447f))
* **ci:** find the acctest summary when only one job ran ([5dce8d2](https://github.com/G-Core/terraform-provider-gcore/commit/5dce8d2d56d61565c4b3a5e820c62a2a0faca44d))
* **cloud:** add a router gateway back without network_id ([d27da3f](https://github.com/G-Core/terraform-provider-gcore/commit/d27da3f075c7b53dcfc9e857370512154f9fe043))
* **cloud:** allow GPU cluster replacement under user_data ignore_changes ([a65077b](https://github.com/G-Core/terraform-provider-gcore/commit/a65077b1d5b1c544572ef1bd7247ddb647facb6f))
* **cloud:** create networks without a hidden router ([c6e952b](https://github.com/G-Core/terraform-provider-gcore/commit/c6e952b39749857699406b348e0de2d6fa4ffcd1))
* **cloud:** create subnets without connecting them to a router ([6698ced](https://github.com/G-Core/terraform-provider-gcore/commit/6698cedb6ca67bb3f6ff5e163524ad5798b086c5))
* **cloud:** do not replace an imported GPU cluster over an empty volume tags map ([a5ed2bb](https://github.com/G-Core/terraform-provider-gcore/commit/a5ed2bb362560cb6b5e362bc1c9d97efff40cb41))
* **cloud:** guard task ids and keep creator_task_id stable in plans ([3cef72e](https://github.com/G-Core/terraform-provider-gcore/commit/3cef72e0bfa09f9cdab9c8aff78009254bb78887))
* **cloud:** import GPU clusters with passwords ([9b36930](https://github.com/G-Core/terraform-provider-gcore/commit/9b36930380c67d50369538da765af006a915d0d5))
* **cloud:** import virtual GPU volume tags ([ce54602](https://github.com/G-Core/terraform-provider-gcore/commit/ce5460292afe0469406379a292174f6c257bd77c))
* **cloud:** keep file share quotas the config omits ([6eb2cf8](https://github.com/G-Core/terraform-provider-gcore/commit/6eb2cf8bb395523d49ac5dc39fc53256f77fcbda))
* **cloud:** keep gpu virtual cluster managed_by from planning as unknown ([bd582b8](https://github.com/G-Core/terraform-provider-gcore/commit/bd582b8344fb4ae920944228c9bb834cf8e4945a))
* **cloud:** keep password_wo_version for imported GPU clusters ([f9e19d1](https://github.com/G-Core/terraform-provider-gcore/commit/f9e19d142011aac3742441a19a252de1bbfee53b))
* **cloud:** keep the planned volume tags when a GPU cluster update removes one ([ad9c7db](https://github.com/G-Core/terraform-provider-gcore/commit/ad9c7db57c6c59badc953d2786c70f32ad97c2e7))
* **cloud:** keep the stored user_data when a GPU baremetal re-image does not change it ([0df91f7](https://github.com/G-Core/terraform-provider-gcore/commit/0df91f774927dff8e92a1fef7ff0e1067c2b7e04))
* **cloud:** let a forced replace through GPU baremetal credential guards ([95efc59](https://github.com/G-Core/terraform-provider-gcore/commit/95efc5961bbf498deb0f03fb89bb6f0a92a308eb))
* **cloud:** let a forced replace through when a GPU baremetal re-image would send masked user_data ([37ac2cb](https://github.com/G-Core/terraform-provider-gcore/commit/37ac2cbd56925845cd957002a4d7fdae4a44a0e8))
* **cloud:** mark file share quota as computed in Terraform ([1bc5757](https://github.com/G-Core/terraform-provider-gcore/commit/1bc5757d3aa2751d0d747e849d97f5ebc568f825))
* **cloud:** mark user_data sensitive ([615dcc6](https://github.com/G-Core/terraform-provider-gcore/commit/615dcc6c0c9d1af8dbfd7b9b6499edf0d4302cb9))
* **cloud:** match instance interfaces by identity on update ([0b51666](https://github.com/G-Core/terraform-provider-gcore/commit/0b51666b3b6299992d7fab4fb223427488746ac1))
* **cloud:** poll for inference secret deletion ([27cef5a](https://github.com/G-Core/terraform-provider-gcore/commit/27cef5acc0b95be0318f733a6ce910c6f7078dc0))
* **cloud:** read nested filter blocks only inside their nil guard ([d9c1888](https://github.com/G-Core/terraform-provider-gcore/commit/d9c18886d82d4c5274e356500edc5acb542efebb))
* **cloud:** refresh removed router gateways ([291ded9](https://github.com/G-Core/terraform-provider-gcore/commit/291ded9422cf5419eb14de35b85d48e66be7c067))
* **cloud:** reject an empty file share quota on create ([d530e9d](https://github.com/G-Core/terraform-provider-gcore/commit/d530e9dce5acdb71a24b1cf7695d1f1a7d963dcc))
* **cloud:** remove read-only noise fields from the terraform schemas ([30520e3](https://github.com/G-Core/terraform-provider-gcore/commit/30520e3932a1f5737fa82b59e0ad10f5cda37d3d))
* **cloud:** remove read-only noise fields from the terraform schemas ([67b1e0a](https://github.com/G-Core/terraform-provider-gcore/commit/67b1e0a62c555ad3a83e853c8a7b86e49f09db2d))
* **cloud:** save instance volume changes as each one finishes ([0aede4a](https://github.com/G-Core/terraform-provider-gcore/commit/0aede4a0b42ba6def2884ef837e56cdedeed7e95))
* **cloud:** sweep Kubernetes before security groups ([a10b6f1](https://github.com/G-Core/terraform-provider-gcore/commit/a10b6f12f4c071619fe41f591a4d3d2826f3112c))
* **cloud:** validate GPU virtual cluster file shares and document a working example ([c253889](https://github.com/G-Core/terraform-provider-gcore/commit/c253889aa4920db5a99a24415a7d8dc134d0568a))
* **fastedge:** delete secret slots removed from the configuration ([a4a6f77](https://github.com/G-Core/terraform-provider-gcore/commit/a4a6f77ecef0a65d2ed8c9efd898540ceae1a0ac))
* **fastedge:** page app logs on count instead of deprecated total_count ([3cdbece](https://github.com/G-Core/terraform-provider-gcore/commit/3cdbecec1d7e0b94c13e277f3ad35d7a5939d829))
* **fastedge:** send owned when creating or updating a template ([2b9def9](https://github.com/G-Core/terraform-provider-gcore/commit/2b9def9da750b79806e5d240311535ab61291c6e))
* **iam:** make account overview name non-nullable ([631e471](https://github.com/G-Core/terraform-provider-gcore/commit/631e4717d2dedbf4d291536af6fe42bce1bf6a4f))
* **sdk:** send nested query filters with brackets ([ca6afc5](https://github.com/G-Core/terraform-provider-gcore/commit/ca6afc5a90dea3d2003499208bf5efbd1533d36b))
* **storage:** send null to clear bucket cors and lifecycle ([ead873d](https://github.com/G-Core/terraform-provider-gcore/commit/ead873d7935b1e1b38937234dc442997cd00bcfa))
* **streaming:** page directories, share item type, wrap update ([72e2580](https://github.com/G-Core/terraform-provider-gcore/commit/72e2580cc2aca57cd5fb4ff15e3441d8634b24ec))
* **streaming:** wrap directory create and get responses ([3f353b6](https://github.com/G-Core/terraform-provider-gcore/commit/3f353b6fd863bc27460a53cc42b9b4421830dc94))
* **sweep:** count a 404 on delete as a successful delete ([57d39e3](https://github.com/G-Core/terraform-provider-gcore/commit/57d39e36e8dbecf9b2d5806e2785ec13b47cdbe9))
* **terraform:** manage placement group membership on instances ([58bdf96](https://github.com/G-Core/terraform-provider-gcore/commit/58bdf96c00066d61ea17c0bd467ab8f3e17c602e))
* **terraform:** remove rules from the CDN resource ([9b4c507](https://github.com/G-Core/terraform-provider-gcore/commit/9b4c507d962cd4977c75ff978e9586ceeaf8b820))
* **terraform:** remove rules from the CDN resource ([45205d5](https://github.com/G-Core/terraform-provider-gcore/commit/45205d57b8b314b6451b2a9e32e5544d08fd1911))
* **waap:** read API Discovery settings back after the PATCH ([fd8d9c9](https://github.com/G-Core/terraform-provider-gcore/commit/fd8d9c9dab7cefd3d951e58cf9bd9f9601fc7327))
* **waap:** reject non-empty maps for rule actions without settings ([21e872f](https://github.com/G-Core/terraform-provider-gcore/commit/21e872f35a6bedba9b24a182f6ef173f63c8cd5b))


### Chores

* **acctest:** refresh known-failure tracking ([aad134a](https://github.com/G-Core/terraform-provider-gcore/commit/aad134ab82cd97e16689eca7382f1dac57853b5b))
* **cdn:** update cdn OpenAPI spec ([701f680](https://github.com/G-Core/terraform-provider-gcore/commit/701f680abc408fd114a7dabdff7284344c63fca1))
* **cdn:** update cdn OpenAPI spec ([f8db574](https://github.com/G-Core/terraform-provider-gcore/commit/f8db574e5f188d427a77678195b01cb8d3ddfc90))
* **cdn:** update cdn OpenAPI spec ([070a6f5](https://github.com/G-Core/terraform-provider-gcore/commit/070a6f5bd91c9ca16ef81a256e372e3fa6bfa01c))
* **cdn:** update cdn OpenAPI spec ([cba2903](https://github.com/G-Core/terraform-provider-gcore/commit/cba2903f8458f12ecadbef1faf1cf396497b2b12))
* **cdn:** update cdn OpenAPI spec ([34b2200](https://github.com/G-Core/terraform-provider-gcore/commit/34b22006bbd68c06ea4b3aa9d7a660fa8e6b8969))
* **cdn:** update cdn OpenAPI spec ([4058df8](https://github.com/G-Core/terraform-provider-gcore/commit/4058df82f0a32b3c4582d1b040fdf3e3c6881881))
* **cdn:** update cdn OpenAPI spec ([99c244a](https://github.com/G-Core/terraform-provider-gcore/commit/99c244af1b2aa6fab92879dbe8c69e8e8aceb7ef))
* **cloud:** format user data tests ([4b1d553](https://github.com/G-Core/terraform-provider-gcore/commit/4b1d553a5c174731df01ee6e8fc9e54a84a45cee))
* **cloud:** restore router migration guidance ([61c15ad](https://github.com/G-Core/terraform-provider-gcore/commit/61c15adf75905a4d469298bc7a3da353b84bc1fa))
* **cloud:** update cloud OpenAPI spec ([ded5ce3](https://github.com/G-Core/terraform-provider-gcore/commit/ded5ce328a57ef4373fccd35082675596e40ff21))
* **cloud:** update cloud OpenAPI spec ([faf3dbc](https://github.com/G-Core/terraform-provider-gcore/commit/faf3dbc24e577dab819dc58639720618561a8d78))
* **cloud:** update cloud OpenAPI spec ([0181c78](https://github.com/G-Core/terraform-provider-gcore/commit/0181c78ce175a95934230eff6d01f05d1fb3b8a3))
* **cloud:** update cloud OpenAPI spec ([68b4475](https://github.com/G-Core/terraform-provider-gcore/commit/68b4475e57230ef08f43a8948ea8b04ff7fb8097))
* **cloud:** update cloud OpenAPI spec ([d77940f](https://github.com/G-Core/terraform-provider-gcore/commit/d77940fc65dfea5b5951d7b009d763dd682449c7))
* **cloud:** update cloud OpenAPI spec and skip task_id for instances, volumes and file shares ([7be88e3](https://github.com/G-Core/terraform-provider-gcore/commit/7be88e3b3a420ec35284a55eadb60338aa6a9d06))
* **dns:** update dns OpenAPI spec ([723f9a8](https://github.com/G-Core/terraform-provider-gcore/commit/723f9a866f69faf3cf87633ef0d001175bc61977))
* **dns:** update dns OpenAPI spec ([d9000ed](https://github.com/G-Core/terraform-provider-gcore/commit/d9000ed6a40db9e4f3ba2df9172ccd10c6664c7e))
* **fastedge:** update fastedge OpenAPI spec ([35497e1](https://github.com/G-Core/terraform-provider-gcore/commit/35497e1f4ad49ef558dfe13f07899d1e45c26e8d))
* **fastedge:** update fastedge OpenAPI spec ([6cc4db3](https://github.com/G-Core/terraform-provider-gcore/commit/6cc4db3dce700be4d2dc4aa234dc6dc7fe3e247a))
* **fastedge:** update fastedge OpenAPI spec ([5f8933a](https://github.com/G-Core/terraform-provider-gcore/commit/5f8933a18e6844ec326a3562738168464cb85bc4))
* **iam:** update iam OpenAPI spec ([d83e653](https://github.com/G-Core/terraform-provider-gcore/commit/d83e653a1b7a5fd64b10be1beacc815aa60b9599))
* reseal custom code from G-Core/gcore-cli-staging@f8a800d1bd4e09d39e0164fafc113923e9de38ff ([4dcecf1](https://github.com/G-Core/terraform-provider-gcore/commit/4dcecf120db23d92eaf8467deaddee84cc053c1d))
* reseal custom code from G-Core/terraform-provider-gcore-staging@a00f152f42e5b1c397ce7f046002475f2721b9aa ([902e696](https://github.com/G-Core/terraform-provider-gcore/commit/902e696f236a63f4450b2d4427e0747c54f4d77a))
* reseal custom code from G-Core/terraform-provider-gcore-staging@ead873d7935b1e1b38937234dc442997cd00bcfa ([e17abff](https://github.com/G-Core/terraform-provider-gcore/commit/e17abff1880c045c79b30dde466671a41b150d10))
* **storage:** update storage OpenAPI spec ([6c297ab](https://github.com/G-Core/terraform-provider-gcore/commit/6c297ab0b35064137941ec0d6c588b9e34028474))
* **storage:** update storage OpenAPI spec ([ec3fc97](https://github.com/G-Core/terraform-provider-gcore/commit/ec3fc97744e73199417d1bf485b017b6c86cfacb))
* **terraform:** reseal custom code on top of staging main ([ff2b73b](https://github.com/G-Core/terraform-provider-gcore/commit/ff2b73ba804e301582b078f0f7799c4138cfbd18))
* **terraform:** reseal custom code on top of staging main ([0f9b0be](https://github.com/G-Core/terraform-provider-gcore/commit/0f9b0be5e8c157e90bc0650dd7cc3f560be9f0a7))
* **waap:** update waap OpenAPI spec ([e7c8930](https://github.com/G-Core/terraform-provider-gcore/commit/e7c8930d5bda049f77796ba8a516eaed303d2fb5))
* **waap:** update waap OpenAPI spec ([9a30cda](https://github.com/G-Core/terraform-provider-gcore/commit/9a30cda15ef1dd55608122b25acb163f6033cf25))
* **waap:** update waap OpenAPI spec ([95c1075](https://github.com/G-Core/terraform-provider-gcore/commit/95c10754358de997577c8290730635ab8fbbf735))


### Documentation

* add v0 to v2 migration skill ([2f6aabb](https://github.com/G-Core/terraform-provider-gcore/commit/2f6aabb5ffc3d23efbe8dd40ae46092a5da7a018))
* **cdn:** add client config to the v0 to v2 migration mapping ([aed1e7b](https://github.com/G-Core/terraform-provider-gcore/commit/aed1e7b5057ad58b3fa89e068e1b2c44a3d7b13e))
* **cdn:** update S3 credential and certificate examples ([c8f667a](https://github.com/G-Core/terraform-provider-gcore/commit/c8f667a1e6486f0c54acabdeb296dce0833588fa))
* **cloud:** add a router to the floating IP examples ([ed60d28](https://github.com/G-Core/terraform-provider-gcore/commit/ed60d285c65c4ee1e1319aaaa8b757dadc07550f))
* **cloud:** add a router to the k8s cluster examples ([4aadc1e](https://github.com/G-Core/terraform-provider-gcore/commit/4aadc1eb3af0795164ab050c6406eff55ece592e))
* **cloud:** add import section to the load balancer pool member docs ([dc0a1f6](https://github.com/G-Core/terraform-provider-gcore/commit/dc0a1f691ff22f521bf426bb02a472b7bc5ded8e))
* **cloud:** drop the router gateway type from the floating IP examples ([0c290b3](https://github.com/G-Core/terraform-provider-gcore/commit/0c290b3d343f3d3796b0310363ebc746f2b58219))
* **cloud:** drop the router gateway type from the k8s cluster examples ([7547e2b](https://github.com/G-Core/terraform-provider-gcore/commit/7547e2b39ffd140175cc4ed14a51e8775f3613ea))
* **cloud:** explain file share quotas ([11304b8](https://github.com/G-Core/terraform-provider-gcore/commit/11304b812dde9300723482b9832cc9a044928a39))
* **cloud:** explain that a new subnet has no router ([8b1968a](https://github.com/G-Core/terraform-provider-gcore/commit/8b1968a50693aaeee77262a0cd32ab5a839f8182))
* **cloud:** read the k8s cluster example version from a data source ([3006ef7](https://github.com/G-Core/terraform-provider-gcore/commit/3006ef7a2ac030b97ec053a5cb5fc7b2e8058bf9))
* **cloud:** say the GPU baremetal guards only warn on a forced replace ([a9070d3](https://github.com/G-Core/terraform-provider-gcore/commit/a9070d36d8a2e44aafdceeecffd462712926f455))
* **cloud:** stop documenting instance_id on load balancer pool members ([a00f152](https://github.com/G-Core/terraform-provider-gcore/commit/a00f152f42e5b1c397ce7f046002475f2721b9aa))
* **cloud:** use cni.provider in the k8s cluster VAST example ([6732cc8](https://github.com/G-Core/terraform-provider-gcore/commit/6732cc848d1a879188b8d8e704f5bede375037c1))
* map bare metal servers in the migration skill ([04487f7](https://github.com/G-Core/terraform-provider-gcore/commit/04487f7a4bab1d2568eea3077a1b177fd7b854ba))
* map CDN and WAAP types in the migration skill ([a8d6eae](https://github.com/G-Core/terraform-provider-gcore/commit/a8d6eae1b6ec122c85f64b9003279eff84de2a09))
* map WAAP settings and custom rules in the migration skill ([acc889f](https://github.com/G-Core/terraform-provider-gcore/commit/acc889ff043f1f64fa4271ce62c15f2bce8db865))
* **terraform:** regenerate from custom templates ([5e92583](https://github.com/G-Core/terraform-provider-gcore/commit/5e92583da4261ebc2a4c68e146dac06c1518c810))
* **terraform:** regenerate from custom templates ([0ee0014](https://github.com/G-Core/terraform-provider-gcore/commit/0ee0014a6bea8fad2e64580096fcc18edee70c69))
* **terraform:** regenerate from custom templates ([43a9135](https://github.com/G-Core/terraform-provider-gcore/commit/43a91359f6d48645eae55ab16aab151204f829b1))
* **terraform:** regenerate from custom templates ([2815b5b](https://github.com/G-Core/terraform-provider-gcore/commit/2815b5b844b024222e215061db88dffe1fa6167e))
* **terraform:** regenerate from custom templates ([4a07e28](https://github.com/G-Core/terraform-provider-gcore/commit/4a07e281725484d26e4deccb8085ccb3c6584b70))
* **terraform:** regenerate from custom templates ([f9e899a](https://github.com/G-Core/terraform-provider-gcore/commit/f9e899a4861019228e147bdda122fbe767e55145))
* **terraform:** regenerate from custom templates ([38c7899](https://github.com/G-Core/terraform-provider-gcore/commit/38c7899a27cd3287e9b41eabfe1241b7128d309a))
* **terraform:** regenerate from custom templates ([33f8872](https://github.com/G-Core/terraform-provider-gcore/commit/33f887241f41eefb0c52d8a2e9a6c710740f34a9))
* **terraform:** regenerate from custom templates ([23b017c](https://github.com/G-Core/terraform-provider-gcore/commit/23b017cc6586482afcb68d4f02b36ee65e11c979))
* **terraform:** regenerate from custom templates ([87c9728](https://github.com/G-Core/terraform-provider-gcore/commit/87c972800617389babbeae9284f7559c1c9919b6))
* **terraform:** regenerate from custom templates ([81eb3ad](https://github.com/G-Core/terraform-provider-gcore/commit/81eb3ad3d1b0757b23f4c6fdd3bdc9283df92d89))
* **terraform:** regenerate from custom templates ([6db7714](https://github.com/G-Core/terraform-provider-gcore/commit/6db77149f0514cd2ec501b341811a5b8fc3640b7))
* **terraform:** regenerate from custom templates ([506b4b6](https://github.com/G-Core/terraform-provider-gcore/commit/506b4b6e3bc0f5668803688fe676bd3723f2ae56))
* **terraform:** regenerate from custom templates ([fe84c5a](https://github.com/G-Core/terraform-provider-gcore/commit/fe84c5acf86a353473c27bf314f2a9506342a042))
* **terraform:** regenerate from custom templates ([1d6966c](https://github.com/G-Core/terraform-provider-gcore/commit/1d6966c5d2eeb2c57830805a97e22cc314ba6c48))
* **terraform:** regenerate from custom templates ([51af4c5](https://github.com/G-Core/terraform-provider-gcore/commit/51af4c5e93abcbf41f860d8b8c6d2285b69e4211))
* **terraform:** regenerate from custom templates ([74d5d5a](https://github.com/G-Core/terraform-provider-gcore/commit/74d5d5a6a5e43781ef8bdf45de85e4e1c49a274d))
* **terraform:** regenerate from custom templates ([0915810](https://github.com/G-Core/terraform-provider-gcore/commit/0915810018ee2c7e7b02a899020f2dac9f70429a))
* **terraform:** regenerate from custom templates ([a275fe6](https://github.com/G-Core/terraform-provider-gcore/commit/a275fe64677b3a955d81eb32f8bf32c3a27e1442))
* **terraform:** regenerate from custom templates ([c20d5da](https://github.com/G-Core/terraform-provider-gcore/commit/c20d5da16a94382d563ddbc056533a773deaa18c))
* **terraform:** regenerate from custom templates ([2b712e1](https://github.com/G-Core/terraform-provider-gcore/commit/2b712e1875f3fc317d25bb57ee6937ea02a61de1))
* **terraform:** regenerate from custom templates ([b73096f](https://github.com/G-Core/terraform-provider-gcore/commit/b73096faeb78e7795572f93aedc258cba8cc1676))
* **terraform:** regenerate from custom templates ([4198cf8](https://github.com/G-Core/terraform-provider-gcore/commit/4198cf8e7a41572702bfa1b28169e974960c2cc3))
* **waap:** explain how gcore_waap_domain_api_discovery_settings creates, deletes and migrates settings ([7d63275](https://github.com/G-Core/terraform-provider-gcore/commit/7d63275ba85a3f96d203d47653a189779c141914))
* **waap:** explain how gcore_waap_domain_settings creates, deletes and migrates settings ([6da25b2](https://github.com/G-Core/terraform-provider-gcore/commit/6da25b2313904ff52b49490f10c9982ea55de06f))

## [2.0.0-rc.3](https://github.com/G-Core/terraform-provider-gcore/compare/v2.0.0-rc.2...v2.0.0-rc.3) (2026-10-30)


### ⚠ BREAKING CHANGES

* **terraform:** remove inline rules from the security group resource
* **cloud:** remove healthmonitor from gcore_cloud_load_balancer_pool
* **cloud:** migrate cost reports to v2 endpoints
* **streaming:** remove read-only fields from playlist params
* **cdn:** drop create-only origin from gcore_cdn_resource
* **terraform:** load balancer private VIP only via vip_port_id
* **waap:** add terraform resource for WAAP domain policies
* **waap:** map new WAAP endpoints and move rule sets to v2
* **security-iaas:** update profile template filtering and fields
* **iam:** remove activating service status
* **cloud:** make the GPU cluster interface name read-only

### Features

* **cdn:** add CDN alias endpoints and alias usage statistics ([7db1fb7](https://github.com/G-Core/terraform-provider-gcore/commit/7db1fb760a0f07ced58416b18841eaaeca97e339))
* **cdn:** add certificate usage method ([e9f3c38](https://github.com/G-Core/terraform-provider-gcore/commit/e9f3c3832f391b5771e3e1bed67e7da995ef3d2b))
* **cloud:** add FAILED inference instance status, deprecate include_prices on flavor lists ([d03888c](https://github.com/G-Core/terraform-provider-gcore/commit/d03888cbfc75f5bb4fc234b5f22d7a5712d68ba1))
* **cloud:** add router metrics endpoint ([6976ada](https://github.com/G-Core/terraform-provider-gcore/commit/6976ada373afb641938b654ad12be0c39d09299b))
* **cloud:** migrate cost reports to v2 endpoints ([357df01](https://github.com/G-Core/terraform-provider-gcore/commit/357df01f8352d544ff82de100ced9c6c751c7f82))
* **cloud:** poll task-backed health monitor create and update, wait for delete to settle ([91d3fc3](https://github.com/G-Core/terraform-provider-gcore/commit/91d3fc3177a7ddf025d54e3ea9ea90224505f37f))
* **cloud:** remove healthmonitor from gcore_cloud_load_balancer_pool ([749ef27](https://github.com/G-Core/terraform-provider-gcore/commit/749ef27767eefdb2f9cb74e61c0dc6ca55509cef))
* **cloud:** retype volumes in place ([d87983d](https://github.com/G-Core/terraform-provider-gcore/commit/d87983d99aa7fc11ea328044b789da9be9cd9cf3))
* **dns:** add secondary-zone filter ([551ca1f](https://github.com/G-Core/terraform-provider-gcore/commit/551ca1fdea293b21da4f6255ae87067d2e92c2ff))
* introduce import-adoption marker and plan modifiers ([05e761a](https://github.com/G-Core/terraform-provider-gcore/commit/05e761a8ffa9bde31ee7b6df2a7062eb07db9554))
* **security-iaas:** update profile template filtering and fields ([a02ad4e](https://github.com/G-Core/terraform-provider-gcore/commit/a02ad4e69d1fa6aec4e639d1cfbda009036f4b45))
* **storage:** add import support to gcore_storage_object_storage_bucket ([ff88482](https://github.com/G-Core/terraform-provider-gcore/commit/ff8848208f53fbb728966b4e056cbf4241928176))
* **storage:** add location type filter and bucket create config ([7a652e2](https://github.com/G-Core/terraform-provider-gcore/commit/7a652e2f97767eb190cec25d468a36bb2f745ec4))
* **terraform:** load balancer private VIP only via vip_port_id ([76b0197](https://github.com/G-Core/terraform-provider-gcore/commit/76b019712f0c159c1ecaba0b082b336f612eb985))
* **waap:** add ASN filters to analytics and ASN condition to custom rules ([271317c](https://github.com/G-Core/terraform-provider-gcore/commit/271317c6d46c9d52c82f5c17292607014a1baf76))
* **waap:** add gcore_waap_domain_advanced_rule terraform resource and data source ([c8cbc61](https://github.com/G-Core/terraform-provider-gcore/commit/c8cbc6136cfeade2363f96eb9fe43be216c78145))
* **waap:** add gcore_waap_domain_custom_rule terraform resource ([7d6c9cd](https://github.com/G-Core/terraform-provider-gcore/commit/7d6c9cd1448ff6a76b263f209c1483210b5a5763))
* **waap:** add get method for domain policies ([f97a2e2](https://github.com/G-Core/terraform-provider-gcore/commit/f97a2e2c672f01803026b76f5457775e0dd58e31))
* **waap:** add terraform resource for WAAP domain firewall rules ([91f3a04](https://github.com/G-Core/terraform-provider-gcore/commit/91f3a047ed51d6f5ee0737ad694119b9bb814dc0))
* **waap:** add terraform resource for WAAP domain policies ([c44dc11](https://github.com/G-Core/terraform-provider-gcore/commit/c44dc114c53fb3a728e12a2c62cc18c034841150))
* **waap:** add traffic_types filter to analytics endpoints ([419216b](https://github.com/G-Core/terraform-provider-gcore/commit/419216bb25f1d8e1358b71a9025aa2b489aa8fcd))
* **waap:** custom code for gcore_waap_domain_custom_rule ([806f33d](https://github.com/G-Core/terraform-provider-gcore/commit/806f33d7f5cf65d08905c2c850741bba1dc3e72f))
* **waap:** gcore_waap_domain_advanced_rule custom code ([a72d625](https://github.com/G-Core/terraform-provider-gcore/commit/a72d6258d76e4cc6b07617d71764b13269d11760))
* **waap:** generate terraform read and import for gcore_waap_domain_policy ([eb35089](https://github.com/G-Core/terraform-provider-gcore/commit/eb350893df02c713c84e52ee75d1ada1757907bd))
* **waap:** map new WAAP endpoints and move rule sets to v2 ([bdffe4b](https://github.com/G-Core/terraform-provider-gcore/commit/bdffe4bb1a8f062c6b51fef3e6a7becfef692b28))
* **waap:** read waap_domain_policy state from the policies list ([3a7c362](https://github.com/G-Core/terraform-provider-gcore/commit/3a7c362af6e5d97dd54d70797c0eff13363e4694))


### Bug Fixes

* **cdn:** accept Gcore Object Storage origins in gcore_cdn_origin_group ([f119f5c](https://github.com/G-Core/terraform-provider-gcore/commit/f119f5c9a56de8d4ed5810f68ba280acb0c317f8))
* **cdn:** drop create-only origin from gcore_cdn_resource ([9322162](https://github.com/G-Core/terraform-provider-gcore/commit/93221629962e5bdf5bd3780ec750a0ffd8dc2da8))
* **cdn:** stop perpetual drift on unset gcore_cdn_resource options ([b20e7b2](https://github.com/G-Core/terraform-provider-gcore/commit/b20e7b23b66be08e6be2d2c0f7accd2a43a9d314))
* **cdn:** stop replacing uploaded gcore_cdn_certificate on every apply ([5c78ef4](https://github.com/G-Core/terraform-provider-gcore/commit/5c78ef44cc897e55e2f806c9aa0df9c8030dab95))
* **ci:** validate GitHub App release credentials ([86d6d40](https://github.com/G-Core/terraform-provider-gcore/commit/86d6d4094b29f4b284a369b8e7707290e4a28691))
* **cloud:** allow omitted port IP addresses and null tags ([0cfa8e9](https://github.com/G-Core/terraform-provider-gcore/commit/0cfa8e970b8446d217354ebab2af054e605e74a6))
* **cloud:** force replacement for create-only volume changes ([d48cbc3](https://github.com/G-Core/terraform-provider-gcore/commit/d48cbc3c6da088669a5c5d17d92c2ac5b928ac90))
* **cloud:** keep GPU virtual image import from forcing replacement ([ed77876](https://github.com/G-Core/terraform-provider-gcore/commit/ed7787695fe5a1c705457367750dac246faeb465))
* **cloud:** keep instance image import from forcing replacement ([fc64351](https://github.com/G-Core/terraform-provider-gcore/commit/fc64351f09af00a5c00c2a7abefb5793bf5d9956))
* **cloud:** keep load balancer listener import from forcing replacement ([6232579](https://github.com/G-Core/terraform-provider-gcore/commit/6232579f72b2e38848f41f5e0ff7399b046652e6))
* **cloud:** keep load balancer pool import from forcing replacement ([f2fd985](https://github.com/G-Core/terraform-provider-gcore/commit/f2fd9850ecb7fa141c5c5f7a9fc3f9ba9af64a7d))
* **cloud:** make the GPU cluster interface name read-only ([63484ee](https://github.com/G-Core/terraform-provider-gcore/commit/63484eef2bea95eab49bcdfcdd12e59bc2e8b0c2))
* **cloud:** manage imported secrets without replacement ([f9d0968](https://github.com/G-Core/terraform-provider-gcore/commit/f9d0968c0f3e4d7de5eec0681e66752fa8dc61c5))
* **cloud:** stop DDN file share drift and empty update requests ([ddad4df](https://github.com/G-Core/terraform-provider-gcore/commit/ddad4dff6f23f1c3a1257b605e5950989eafecf6))
* **cloud:** stop replacing subnet on in-place updates ([eaf8eb7](https://github.com/G-Core/terraform-provider-gcore/commit/eaf8eb76194c66770cb62938d2baf760d155e764))
* **cloud:** warn before an update re-images a GPU baremetal cluster ([5f83e3a](https://github.com/G-Core/terraform-provider-gcore/commit/5f83e3a9d3547f9b9c603ee0f9a5b6150a6ef502))
* **iam:** remove activating service status ([0d47e23](https://github.com/G-Core/terraform-provider-gcore/commit/0d47e23839edbefecebe272759d32d980c550b35))
* **storage:** keep bucket policy planned ([af10477](https://github.com/G-Core/terraform-provider-gcore/commit/af104770e363695984c46c8f73bad6fad117c7b0))
* **storage:** refresh bucket configuration on read ([104f69d](https://github.com/G-Core/terraform-provider-gcore/commit/104f69df30e6825b40008ed22d069b851a5cda33))
* **storage:** reject bucket clear values in configuration ([#160](https://github.com/G-Core/terraform-provider-gcore/issues/160)) ([a4ddcd2](https://github.com/G-Core/terraform-provider-gcore/commit/a4ddcd21f53ace20b5abdc92f73b10c02c915bc4))
* **storage:** report every bucket config error ([04cf6c6](https://github.com/G-Core/terraform-provider-gcore/commit/04cf6c6540fdc61677d0bde63835cf8e33c2178a))
* **storage:** treat bucket CORS allowed_origins as a set ([2c87a5e](https://github.com/G-Core/terraform-provider-gcore/commit/2c87a5e318d3446d4378daa3f98bdb9bcf46ea95))
* **streaming:** remove read-only fields from playlist params ([b11bc7c](https://github.com/G-Core/terraform-provider-gcore/commit/b11bc7ca290d7848de682e569dd2f8588486b87d))
* **sweep:** delete only resources named with the test prefix ([527e477](https://github.com/G-Core/terraform-provider-gcore/commit/527e477498e4f75ec96f7a812c2052d73646b0a9))
* **terraform:** remove inline rules from the security group resource ([45673be](https://github.com/G-Core/terraform-provider-gcore/commit/45673befe63e2bb912d8da35cfefa06fa28ae5c5))
* **waap:** disallow null in rule update params ([be63720](https://github.com/G-Core/terraform-provider-gcore/commit/be637207f96eeffe7d848984f80a88161beb67a8))


### Chores

* bump Go to 1.26.10 for eMudhra CA distrust ([#192](https://github.com/G-Core/terraform-provider-gcore/issues/192)) ([d7efa5e](https://github.com/G-Core/terraform-provider-gcore/commit/d7efa5e0667412b0a4e9f71a6fc5b45613dce915))
* **cdn:** update cdn OpenAPI spec ([fcec575](https://github.com/G-Core/terraform-provider-gcore/commit/fcec575eab6963fda59322249f3a7b8b709604bd))
* **cdn:** update cdn OpenAPI spec ([3776985](https://github.com/G-Core/terraform-provider-gcore/commit/37769856bb80f99b06d066c7fbbe2f0313a8d6e9))
* **cloud:** update cloud OpenAPI spec ([3357662](https://github.com/G-Core/terraform-provider-gcore/commit/3357662a757593e60ca2d4e6401112f9df9bdde1))
* **cloud:** update cloud OpenAPI spec ([b4bf069](https://github.com/G-Core/terraform-provider-gcore/commit/b4bf069be6365f56e6e19c155f7e56261459e76e))
* **cloud:** update cloud OpenAPI spec ([eeeddaf](https://github.com/G-Core/terraform-provider-gcore/commit/eeeddaf64d2b59c4ad3590ef3b25bf9b62f6cfb0))
* **cloud:** update cloud OpenAPI spec ([8507b5b](https://github.com/G-Core/terraform-provider-gcore/commit/8507b5b894298af90bb15ff0a225fea9354ff347))
* **cloud:** update cloud OpenAPI spec ([5eca920](https://github.com/G-Core/terraform-provider-gcore/commit/5eca920d8554818fa18f44fb4546e56d3581ee56))
* **cloud:** update cloud OpenAPI spec ([6e9da69](https://github.com/G-Core/terraform-provider-gcore/commit/6e9da69039fddfc578425ef40e9f9874e75bbfee))
* **cloud:** update cloud OpenAPI spec ([30ee5e1](https://github.com/G-Core/terraform-provider-gcore/commit/30ee5e1501075f2aa3fa6521a78aa0fdda9b2d93))
* **dns:** update dns OpenAPI spec ([858ee03](https://github.com/G-Core/terraform-provider-gcore/commit/858ee03e99ad679b06010eb80a5566821b280271))
* **iam:** update iam OpenAPI spec ([1feb428](https://github.com/G-Core/terraform-provider-gcore/commit/1feb428a99f44ecc75a068ad7d71b475f76fdb0b))
* reseal custom code from G-Core/gcore-python-staging@9edb8b3ff2a0e8e7c5db784337125e26bad67055 ([9552779](https://github.com/G-Core/terraform-provider-gcore/commit/9552779ab77591c06aab54f3ca1b7f52fead0881))
* reseal custom code from G-Core/terraform-provider-gcore-staging@d7efa5e0667412b0a4e9f71a6fc5b45613dce915 ([3e6d51d](https://github.com/G-Core/terraform-provider-gcore/commit/3e6d51d8ee7e97a4db1f2432e1ceda531b976760))
* **storage:** update storage OpenAPI spec ([c1652a4](https://github.com/G-Core/terraform-provider-gcore/commit/c1652a4b0083328ae76d8daaf1a5a75b99ffb99e))
* **storage:** update storage OpenAPI spec ([5f815b1](https://github.com/G-Core/terraform-provider-gcore/commit/5f815b120a052e2b4bc1e2b0f69fe5c7a752279a))
* **streaming:** update streaming OpenAPI spec ([6f6af92](https://github.com/G-Core/terraform-provider-gcore/commit/6f6af929f8b0b9ef9e07bc3005335090d28aaf69))
* **waap:** update waap OpenAPI spec ([42ef355](https://github.com/G-Core/terraform-provider-gcore/commit/42ef3556cce4ce370231e79704a6171d68f9a261))
* **waap:** update waap OpenAPI spec ([778a883](https://github.com/G-Core/terraform-provider-gcore/commit/778a883834f8a115a6785cdffdfe3469e26abdc3))
* **waap:** update waap OpenAPI spec ([1905567](https://github.com/G-Core/terraform-provider-gcore/commit/1905567ea1df77364fc0616d354210ec16692e7c))
* **waap:** update waap OpenAPI spec ([4666794](https://github.com/G-Core/terraform-provider-gcore/commit/46667942afd7ff468c26db1956b787a636874d0b))


### Documentation

* **acctest:** fix test infrastructure guidance ([272ac75](https://github.com/G-Core/terraform-provider-gcore/commit/272ac756f3d0b80d4356d55b7736a34af267166a))
* **cdn:** explain how to turn gcore_cdn_resource options off ([2d02fd7](https://github.com/G-Core/terraform-provider-gcore/commit/2d02fd7cc5ae007e1ccc868f4d6d341e99bf3d52))
* **cloud:** document importing a GPU baremetal cluster with password credentials ([0b864aa](https://github.com/G-Core/terraform-provider-gcore/commit/0b864aa80bf08fab5629dca2436b79167bb69029))
* **cloud:** document the load balancer pool health monitor resource with examples ([5875f06](https://github.com/G-Core/terraform-provider-gcore/commit/5875f061d29256f4a2268a7ba7176862a335c126))
* **cloud:** explain file share network configuration ([0f94f23](https://github.com/G-Core/terraform-provider-gcore/commit/0f94f2311c84a157ee27586e98eca44036c635fd))
* **examples:** drop provider-only prereq.tf files ([d733e7c](https://github.com/G-Core/terraform-provider-gcore/commit/d733e7c4206f879d71fbefaac333f882d5bead16))
* **terraform:** regenerate from custom templates ([ed90d26](https://github.com/G-Core/terraform-provider-gcore/commit/ed90d26a9d0efac7eb1779b9384393c97a747f5a))
* **terraform:** regenerate from custom templates ([c12e954](https://github.com/G-Core/terraform-provider-gcore/commit/c12e9549dfa803f124fa88e1c77566049b72c87e))
* **terraform:** regenerate from custom templates ([1b6cdc0](https://github.com/G-Core/terraform-provider-gcore/commit/1b6cdc0cea1c43f34a5747dd9cb2694aeeb70158))
* **terraform:** regenerate from custom templates ([1540004](https://github.com/G-Core/terraform-provider-gcore/commit/1540004a69a41c601c651b39db8572e3ad34254f))
* **terraform:** regenerate from custom templates ([6c08f8b](https://github.com/G-Core/terraform-provider-gcore/commit/6c08f8bcdf62b0497536776e9cd7a61ff85c8fee))
* **terraform:** regenerate from custom templates ([808be3d](https://github.com/G-Core/terraform-provider-gcore/commit/808be3dcd3f85470945e2e1a930eaebaca12b7a7))
* **terraform:** regenerate from custom templates ([6cf3821](https://github.com/G-Core/terraform-provider-gcore/commit/6cf3821d5b340a159bdafbabbd8f934900c07450))
* **terraform:** regenerate from custom templates ([5c38fd4](https://github.com/G-Core/terraform-provider-gcore/commit/5c38fd4798373fe5480f815ccad6898c7d8f8ea9))
* **terraform:** regenerate from custom templates ([2b6ed99](https://github.com/G-Core/terraform-provider-gcore/commit/2b6ed99aa6fafc60548b92465a9e2f5799c6429d))
* **terraform:** regenerate from custom templates ([2cd8e26](https://github.com/G-Core/terraform-provider-gcore/commit/2cd8e26cb9e114e7b35676ba8de872672271edb2))
* **terraform:** regenerate from custom templates ([bfa82c5](https://github.com/G-Core/terraform-provider-gcore/commit/bfa82c50cda6901ce29b7b0a0c41f5ec50052ea9))
* **terraform:** regenerate from custom templates ([a28f88d](https://github.com/G-Core/terraform-provider-gcore/commit/a28f88dc6edac6a762b61b6a28aa78e7cf644e4b))
* **terraform:** regenerate from custom templates ([2e682cb](https://github.com/G-Core/terraform-provider-gcore/commit/2e682cbda38a26c901550b3821d0b800d23a367d))
* **terraform:** regenerate from custom templates ([f5ca203](https://github.com/G-Core/terraform-provider-gcore/commit/f5ca203b6518885ef3423d084e0f4d25f90c0154))
* **terraform:** regenerate from custom templates ([0e387af](https://github.com/G-Core/terraform-provider-gcore/commit/0e387af80ce797f26df4c3462fa438676f95b7bc))
* **terraform:** regenerate from custom templates ([5e8a1e1](https://github.com/G-Core/terraform-provider-gcore/commit/5e8a1e1b7f36ee5ccf68947c106a033a45681786))
* **terraform:** regenerate from custom templates ([40d397f](https://github.com/G-Core/terraform-provider-gcore/commit/40d397f699caf0a04b709ceb2b3eb9c6fac9972a))
* **terraform:** regenerate from custom templates ([2de31c7](https://github.com/G-Core/terraform-provider-gcore/commit/2de31c79ba3a313586ee0ecf52247cffd79f5ed3))
* **terraform:** regenerate from custom templates ([46e5171](https://github.com/G-Core/terraform-provider-gcore/commit/46e5171d68e7d648314ab9f3ac138fb26bff448b))
* **waap:** document gcore_waap_domain_custom_rule with examples ([f6c1457](https://github.com/G-Core/terraform-provider-gcore/commit/f6c1457b7e65e770ceef3e0929ef023c302e45f6))

## [2.0.0-rc.2](https://github.com/G-Core/terraform-provider-gcore/compare/v2.0.0-rc.1...v2.0.0-rc.2) (2026-09-22)


### ⚠ BREAKING CHANGES

* **cloud:** poll lb pool members, replace on address/port, fix drift
* **storage:** make the SFTP password write-only
* **waap:** migrate compatible endpoints to v2
* **cloud:** `url_wo` on gcore_cloud_gpu_virtual_cluster_image is `url` again. Configs using url_wo must rename it back. No state migration is needed: write-only values were never stored in state.

### Features

* **cdn:** add aliases_limit to account limits response ([1ec5b27](https://github.com/G-Core/terraform-provider-gcore/commit/1ec5b2739ddc3a9b858b60d56e537c8e7b5ff193))
* **cdn:** add preset and applied preset terraform resource and data source ([46b6d9a](https://github.com/G-Core/terraform-provider-gcore/commit/46b6d9ae5c2df5dde201429780483c9410cb16b6))
* **cdn:** add preset and applied preset terraform resource and data source ([c014c1b](https://github.com/G-Core/terraform-provider-gcore/commit/c014c1b10db9bb81d7dc7c70b5885170d649e3e6))
* **client:** support polling timeout environment variable ([b0cf243](https://github.com/G-Core/terraform-provider-gcore/commit/b0cf243ebc98cdf945521cab0c2ec9147eee43a9))
* **cloud:** generate the LB pool member methods for terraform and cli ([e7c9402](https://github.com/G-Core/terraform-provider-gcore/commit/e7c94028c72d65aa0c861ed9ef36a14eefc12500))
* **cloud:** poll lb pool members, replace on address/port, fix drift ([703a624](https://github.com/G-Core/terraform-provider-gcore/commit/703a624b120c061bc00c339fc40bb21a12cb847b))
* **dns:** add from/to time filters to rrset failover log ([2579238](https://github.com/G-Core/terraform-provider-gcore/commit/2579238f0f75cb6170a135c0ef675dbd3fd68bb6))
* **storage:** make the SFTP password write-only ([8b7d3d6](https://github.com/G-Core/terraform-provider-gcore/commit/8b7d3d644deca195d7cbfc6497cfb20ab049f366))
* **storage:** SFTP spec update and named write response model ([16cc595](https://github.com/G-Core/terraform-provider-gcore/commit/16cc59590f6030b1694561c64da024f5cd900c3a))
* **waap:** migrate compatible endpoints to v2 ([1b84b16](https://github.com/G-Core/terraform-provider-gcore/commit/1b84b16fb174eb933c2c27330c53d9adf8920fdb))


### Bug Fixes

* **cloud:** keep image import from forcing replacement ([99f7174](https://github.com/G-Core/terraform-provider-gcore/commit/99f7174c28ce7422850582bb2f5db50f3fe6427d))
* **cloud:** keep instance import from forcing replacement ([6d90513](https://github.com/G-Core/terraform-provider-gcore/commit/6d90513123e787299a90bcf1e35125c87d90fd4c))
* **cloud:** mark k8s kubeconfig credentials as sensitive ([7da9002](https://github.com/G-Core/terraform-provider-gcore/commit/7da9002428dea4f51635e275db07654f9548d511))
* **cloud:** recover cow_format when importing a GPU baremetal image ([b7387c5](https://github.com/G-Core/terraform-provider-gcore/commit/b7387c55b11d15ae5b5d810e51077f73875c0dec))
* **cloud:** use the consolidated GPU baremetal cluster settings endpoints ([35819ec](https://github.com/G-Core/terraform-provider-gcore/commit/35819ecc477538cf444fa2e592b3a5847ca6ac75))
* **cloud:** warn before an update reinstalls a bare metal server ([0ddf5ad](https://github.com/G-Core/terraform-provider-gcore/commit/0ddf5ad7ccf3ea504cfc08a0cf8ce5d466a923d4))
* **storage:** mark object storage secret keys as sensitive ([5371c56](https://github.com/G-Core/terraform-provider-gcore/commit/5371c56b4b7efad013356ca5e2f3b55669f51c15))


### Chores

* bump gcore-go to v0.57.0 ([dfa2716](https://github.com/G-Core/terraform-provider-gcore/commit/dfa27164a51be37bf5cf94b6cf0d492a6aca5ebc))
* **cdn:** update cdn OpenAPI spec ([cf0d542](https://github.com/G-Core/terraform-provider-gcore/commit/cf0d542c2db2a0f5ea2fbee382805e2dddf196af))
* **cdn:** update cdn OpenAPI spec ([c67b5a7](https://github.com/G-Core/terraform-provider-gcore/commit/c67b5a77ee47d5d9a53e78aed3f3b67d6533f190))
* **cloud:** update cloud OpenAPI spec ([2bf29f3](https://github.com/G-Core/terraform-provider-gcore/commit/2bf29f3173e40270b92cb0de3f6f3f86b2799d1a))
* **cloud:** update cloud OpenAPI spec ([ac6c135](https://github.com/G-Core/terraform-provider-gcore/commit/ac6c135123999928aea87574770e105265c9f96f))
* **cloud:** update cloud OpenAPI spec ([37a83e1](https://github.com/G-Core/terraform-provider-gcore/commit/37a83e1b2adc98be8ac199c458740d3027a2dfce))
* **cloud:** update cloud OpenAPI spec ([b0f9f60](https://github.com/G-Core/terraform-provider-gcore/commit/b0f9f60f24801a5f7747a2168b4abb80f472f30b))
* **cloud:** update cloud OpenAPI spec ([69107c6](https://github.com/G-Core/terraform-provider-gcore/commit/69107c6c47c51bf5c151e2d9181694e7e36bcc78))
* **fastedge:** update fastedge OpenAPI spec ([ee6e916](https://github.com/G-Core/terraform-provider-gcore/commit/ee6e9169877c42922a24d8a9fe2b648cd15f6ce3))
* reseal custom code from G-Core/terraform-provider-gcore-staging@263a065da6f133ab91190429124b16781309bd84 ([888c295](https://github.com/G-Core/terraform-provider-gcore/commit/888c295d0658d53731d5259d715425ddd5af59da))
* **waap:** update descriptions ([e8479f5](https://github.com/G-Core/terraform-provider-gcore/commit/e8479f51d135c098d9bc59df85a1606b36b5eab3))


### Documentation

* **cdn:** document origin shielding import ([1713530](https://github.com/G-Core/terraform-provider-gcore/commit/17135301e37911a129d3de7e54634763f8fc16b3))
* **terraform:** regenerate from custom templates ([7f53058](https://github.com/G-Core/terraform-provider-gcore/commit/7f53058a6f7d57c461cdeb026f7876211afd9b7d))
* **terraform:** regenerate from custom templates ([d536175](https://github.com/G-Core/terraform-provider-gcore/commit/d5361753a2eb1f142625362f0e6382d5eb529257))
* **terraform:** regenerate from custom templates ([95301e1](https://github.com/G-Core/terraform-provider-gcore/commit/95301e1cc55e79f9d7a90f90451ed134abf499ab))
* **terraform:** regenerate from custom templates ([e72d32e](https://github.com/G-Core/terraform-provider-gcore/commit/e72d32e01edb34ee950703df501d14774835533c))
* **terraform:** regenerate from custom templates ([5c92b1e](https://github.com/G-Core/terraform-provider-gcore/commit/5c92b1e8d27ae20ac4cc35c4e64907b263c77cf5))
* **terraform:** regenerate from custom templates ([807642a](https://github.com/G-Core/terraform-provider-gcore/commit/807642a0eb0d2faaf065d72f9a467698285adcc7))
* **terraform:** regenerate from custom templates ([440f38d](https://github.com/G-Core/terraform-provider-gcore/commit/440f38d5d35e39072c507130f8adc9e26488023b))
* **terraform:** regenerate from custom templates ([f1e49c2](https://github.com/G-Core/terraform-provider-gcore/commit/f1e49c2ee9b223011bdabcf7e979c829976acf15))
* **terraform:** regenerate from custom templates ([83b6dda](https://github.com/G-Core/terraform-provider-gcore/commit/83b6dda29fa084bb38c8c1f8834a21115e9f07df))
* **terraform:** regenerate from custom templates ([729638d](https://github.com/G-Core/terraform-provider-gcore/commit/729638d9077ce8697181de2eeeac56aaa2262685))

## [2.0.0-rc.1](https://github.com/G-Core/terraform-provider-gcore/compare/v2.0.0-alpha.15...v2.0.0-rc.1) (2026-08-31)


### ⚠ BREAKING CHANGES

* **cloud:** remove task_id and tasks from images
* **cloud:** remove task_id and tasks from images
* **terraform:** rename tags_v2 to tags and drop the resource mirror
* **terraform:** rename tags_v2 to tags and drop the resource mirror
* **cdn:** map the applied-preset read endpoint and name the apply response
* **fastedge:** add search/pagination params and paginate the secrets list
* **cloud:** update cloud OpenAPI spec

### Features

* **cdn:** map the applied-preset read endpoint and name the apply response ([0054d19](https://github.com/G-Core/terraform-provider-gcore/commit/0054d199024faa61cdb8d1ba0c6717b1d5079780))
* **cloud:** map the consolidated GPU baremetal cluster endpoints ([deb1561](https://github.com/G-Core/terraform-provider-gcore/commit/deb1561ed4a64f23a0154dd03b5b55af0f4084ee))
* **cloud:** map the lifecycle policy endpoints ([fb2f32e](https://github.com/G-Core/terraform-provider-gcore/commit/fb2f32eda9bd8e64909368fded693ddf060a5131))
* **cloud:** update cloud OpenAPI spec ([d8076a7](https://github.com/G-Core/terraform-provider-gcore/commit/d8076a709425318ffb072569adb357472fbcacde))
* **fastedge:** add search/pagination params and paginate the secrets list ([23a7d37](https://github.com/G-Core/terraform-provider-gcore/commit/23a7d37dbcce85ccf09d25e5f5398778312a17af))
* **terraform:** rename tags_v2 to tags and drop the resource mirror ([b5e589b](https://github.com/G-Core/terraform-provider-gcore/commit/b5e589b16e52bdbded764241d5985dceba8114fe))
* **terraform:** rename tags_v2 to tags and drop the resource mirror ([84551e0](https://github.com/G-Core/terraform-provider-gcore/commit/84551e049393a353f61be0e3daef5512d3d368d0))


### Bug Fixes

* **cloud:** always refresh instance state after update and drop transient task_state from the resource ([c34d1d4](https://github.com/G-Core/terraform-provider-gcore/commit/c34d1d41cdce476a0d584b03afe26db93aa2405d))
* **cloud:** keep bare metal server import from forcing replacement ([dbe3d95](https://github.com/G-Core/terraform-provider-gcore/commit/dbe3d959bed6acf208ec3abb4e0dc492b3f2440c))
* **cloud:** keep load balancer import from forcing replacement ([ae816a6](https://github.com/G-Core/terraform-provider-gcore/commit/ae816a6ca75a9bb9848939fdfe3fb4f6d9f293de))
* **cloud:** keep task_state on the instance resource ([b68392a](https://github.com/G-Core/terraform-provider-gcore/commit/b68392a93373b9eddc420315e4474f32324fb439))
* **cloud:** remove task_id and tasks from images ([9aa2d38](https://github.com/G-Core/terraform-provider-gcore/commit/9aa2d388eb5333f196f1e43c1d4f30f67180ef74))
* **cloud:** remove task_id and tasks from images ([3d0a828](https://github.com/G-Core/terraform-provider-gcore/commit/3d0a82823e771bb4cc62479d2cb97b0de1f561e3))
* **cloud:** stop discarding configured security group rules ([8be0249](https://github.com/G-Core/terraform-provider-gcore/commit/8be024905287835a457dbaa278b44d29dedb1de2))
* **cloud:** stop pinning load balancer tags_v2 to prior state ([66dd9fb](https://github.com/G-Core/terraform-provider-gcore/commit/66dd9fb95e8d7ee78512f86d2321c989c72c76cd))
* **storage:** allow creation of an object storage bucket with an empty cors block ([b526a6d](https://github.com/G-Core/terraform-provider-gcore/commit/b526a6d4c2c22ffcdd7d9a97036dd130c96bd11b))


### Chores

* **cdn:** update cdn OpenAPI spec ([c5ad1fd](https://github.com/G-Core/terraform-provider-gcore/commit/c5ad1fd3d441d3a5c0f93e8fd24548c29dc3cf5b))
* **cloud:** update cloud OpenAPI spec ([5bf431b](https://github.com/G-Core/terraform-provider-gcore/commit/5bf431be628330f9c716b24f24fe9930a8c7689b))
* **dns:** update dns OpenAPI spec ([59be5c0](https://github.com/G-Core/terraform-provider-gcore/commit/59be5c08fa1431ec6f4e16bf9b77d07c066124d1))
* **internal:** add typed variants of requires-replace-unless-adopting ([ac6a464](https://github.com/G-Core/terraform-provider-gcore/commit/ac6a4642feff2b01633e0155d6d6eaa94a2ab510))
* reseal custom code from G-Core/terraform-provider-gcore-staging@5322f819b4df4fc8048c1fae502fa1b2bf5e174d ([a787246](https://github.com/G-Core/terraform-provider-gcore/commit/a787246fead258c221c69f8c817910752318217b))
* **waap:** update waap OpenAPI spec ([55f885f](https://github.com/G-Core/terraform-provider-gcore/commit/55f885ffe1ac29a7a95ad9dafaf6d32ebd86a2c6))
* **waap:** update waap OpenAPI spec ([f9c0c4b](https://github.com/G-Core/terraform-provider-gcore/commit/f9c0c4b3f12f2159d16c50e851fbf587294bf9a6))


### Documentation

* describe v2 as a release candidate ([5322f81](https://github.com/G-Core/terraform-provider-gcore/commit/5322f819b4df4fc8048c1fae502fa1b2bf5e174d))
* **terraform:** regenerate from custom templates ([cae4be9](https://github.com/G-Core/terraform-provider-gcore/commit/cae4be9fce6e98682b5caf8d2b689ad7b1c44eac))
* **terraform:** regenerate from custom templates ([c10a08c](https://github.com/G-Core/terraform-provider-gcore/commit/c10a08c2adcba796edad5be0449d7a8e9fd850df))
* **terraform:** regenerate from custom templates ([6053533](https://github.com/G-Core/terraform-provider-gcore/commit/605353373c5605931cd639781fed94149cca181f))
* **terraform:** regenerate from custom templates ([2259f39](https://github.com/G-Core/terraform-provider-gcore/commit/2259f3999ce816d4236dc3dc095aa8fc3af91d41))
* **terraform:** regenerate from custom templates ([ef72c13](https://github.com/G-Core/terraform-provider-gcore/commit/ef72c13e7399ea5f243474a00ebb2d6eac2259d2))
* **terraform:** regenerate from custom templates ([f939ba3](https://github.com/G-Core/terraform-provider-gcore/commit/f939ba312afa5a8c0c1587d16b4d73f89b3b0dfb))
* **terraform:** regenerate from custom templates ([2fa0d0d](https://github.com/G-Core/terraform-provider-gcore/commit/2fa0d0d8aa8e091388be98df8cff43f39a5e1453))
* **terraform:** regenerate from custom templates ([cdcf212](https://github.com/G-Core/terraform-provider-gcore/commit/cdcf212e3b0058b8088ea5f8d0cd6b42efd07112))
* **terraform:** regenerate from custom templates ([a1cb14b](https://github.com/G-Core/terraform-provider-gcore/commit/a1cb14b89b77483ece829826edc082727b3b3e7a))

## [2.0.0-alpha.15](https://github.com/G-Core/terraform-provider-gcore/compare/v2.0.0-alpha.14...v2.0.0-alpha.15) (2026-08-06)


### ⚠ BREAKING CHANGES

* **cloud:** remove stats and show_stats from load balancer and listener

### Features

* **cdn:** add logs uploader field remapping ([d1e0c5a](https://github.com/G-Core/terraform-provider-gcore/commit/d1e0c5a1b2c27f2b7d696e303f0fafd4ded67f82))
* **cloud:** add console_type parameter to GPU cluster server console endpoint ([8ac41a4](https://github.com/G-Core/terraform-provider-gcore/commit/8ac41a43f37fc94ff4adcc11d7559301abd0478c))
* **cloud:** enable pagination for paginable cloud list endpoints ([e16260f](https://github.com/G-Core/terraform-provider-gcore/commit/e16260fa214aa5af1cacbad00b8e6979089b0b83))
* **cloud:** enable Terraform list data sources for paginated cloud resources ([dbd2b93](https://github.com/G-Core/terraform-provider-gcore/commit/dbd2b9322968c18c0aea3f311e1924f36d71b112))
* **cloud:** expose bare metal server action endpoint ([f396b0f](https://github.com/G-Core/terraform-provider-gcore/commit/f396b0faec87f5a7f62ac28fb647ab82bae8e79e))
* **cloud:** remove stats and show_stats from load balancer and listener ([5d0ca74](https://github.com/G-Core/terraform-provider-gcore/commit/5d0ca74b9f9c6f1cfe1fc93fcd9d686c4be60e8a))


### Bug Fixes

* **cdn:** update logs uploader field remap safely ([d88105e](https://github.com/G-Core/terraform-provider-gcore/commit/d88105e36de3049d21a2cce988e9cac669ac038a))
* **cloud_instance:** apply cleanly when attaching a new interface on update ([0f53b2f](https://github.com/G-Core/terraform-provider-gcore/commit/0f53b2fd76b31bb6daa908ee11cf99c1d8feba4d))
* **cloud:** avoid volume replacement after import ([12ebfab](https://github.com/G-Core/terraform-provider-gcore/commit/12ebfab11ed049d5d76a46b3d386ac0ec40eadf4))
* **cloud:** correlate k8s pool attributes by name instead of list index ([198a8ca](https://github.com/G-Core/terraform-provider-gcore/commit/198a8ca7fa76bfe02310e0ee16dada731797fa50))
* **cloud:** create a load balancer pool without a healthmonitor block ([3ee51f0](https://github.com/G-Core/terraform-provider-gcore/commit/3ee51f05075f3308d2d23ec49be7bbccc204b7d7))
* **cloud:** enforce the gpu cluster interface variant contract ([0e9e4e7](https://github.com/G-Core/terraform-provider-gcore/commit/0e9e4e7b691de8746fc483fc376f6cfc9147fe59))
* **cloud:** extend retry budget on load balancer pool member delete ([4519e9b](https://github.com/G-Core/terraform-provider-gcore/commit/4519e9b1a65898f5d9b6060ad904db134e3a9ac0))
* **cloud:** mark k8s pool security_group_ids computed_optional in Terraform ([c99fab7](https://github.com/G-Core/terraform-provider-gcore/commit/c99fab7acb3d454c3117e3403d720d34e0dd14dc))
* **cloud:** prevent load balancer pool replacement after import ([226bb82](https://github.com/G-Core/terraform-provider-gcore/commit/226bb826d49ccb9f83480359cd76104e0cca8d6f))
* **cloud:** refresh volume state after updates ([bc4cce8](https://github.com/G-Core/terraform-provider-gcore/commit/bc4cce8620d8481f96abed779da7bb43c3028621))
* **cloud:** reuse ObjectUseNullForRemoval for the pool healthmonitor ([fc37728](https://github.com/G-Core/terraform-provider-gcore/commit/fc377289c2278648c6eb76fa438b32f22c39e854))
* **cloud:** stop load balancer computed attributes re-planning as unknown ([9c14c1d](https://github.com/G-Core/terraform-provider-gcore/commit/9c14c1db8e215ce130c90e59d906297a460e9159))
* **cloud:** support k8s pool security_group_ids updates and suppress drift ([9b6ed4b](https://github.com/G-Core/terraform-provider-gcore/commit/9b6ed4b7929044179e3694d928a8f366edc167f8))
* **cloud:** suppress plan drift on gpu cluster computed attributes ([fcb296f](https://github.com/G-Core/terraform-provider-gcore/commit/fcb296f09b8cc2d1ce3bea940aca56ac64ed7d17))
* **cloud:** use the stock replace modifier for vip_ip_family ([de24c93](https://github.com/G-Core/terraform-provider-gcore/commit/de24c93e9508e92867fb535829c18e3e4adf26e1))
* **test:** register every sweeper so it can actually run ([a35c763](https://github.com/G-Core/terraform-provider-gcore/commit/a35c763b64b2457143b3851e91efa78491201a71))


### Chores

* **cdn:** update cdn OpenAPI spec ([7ed6630](https://github.com/G-Core/terraform-provider-gcore/commit/7ed66301e2c28e9dff8ec5781a79bbef8b41c707))
* **cloud:** update cloud OpenAPI spec ([6cab77b](https://github.com/G-Core/terraform-provider-gcore/commit/6cab77bc060ec792d4bf1bd12421fea860ecd90d))
* **dns:** update dns OpenAPI spec ([86dcb39](https://github.com/G-Core/terraform-provider-gcore/commit/86dcb39728120eada2887c17782cc5587069b7c8))
* **dns:** update dns OpenAPI spec ([073679c](https://github.com/G-Core/terraform-provider-gcore/commit/073679c215ec29a682757c9571928bbc27a21ba2))
* reseal custom code from G-Core/terraform-provider-gcore-staging@5d0ca74b9f9c6f1cfe1fc93fcd9d686c4be60e8a ([7342703](https://github.com/G-Core/terraform-provider-gcore/commit/73427039d4164f7e640c118154ffd2d218c454b9))
* reseal custom code from G-Core/terraform-provider-gcore-staging@71efea43dcb2d0762281b147afe60255be9a745c ([9fd3c1d](https://github.com/G-Core/terraform-provider-gcore/commit/9fd3c1dec5ab08d3fbc9397ef08af7116042ee8e))
* **terraform:** reseal custom code against current generated output ([ef09660](https://github.com/G-Core/terraform-provider-gcore/commit/ef096602a171d5ec6d16ce92d794fd65a18dd97b))
* unlink gcore-go-staging ([71efea4](https://github.com/G-Core/terraform-provider-gcore/commit/71efea43dcb2d0762281b147afe60255be9a745c))
* **waap:** update waap OpenAPI spec ([8e5816d](https://github.com/G-Core/terraform-provider-gcore/commit/8e5816d3d8d5c3ece08c2c78fc954a613ecba6cf))


### Documentation

* clarify where internal ticket references may appear ([df921f7](https://github.com/G-Core/terraform-provider-gcore/commit/df921f7944b8a71981eb789f6b213d4fab14853a))
* **terraform:** regenerate from custom templates ([ffe1799](https://github.com/G-Core/terraform-provider-gcore/commit/ffe1799a00ccbed82cc57c7aba8e050c36695902))
* **terraform:** regenerate from custom templates ([9d5f8e4](https://github.com/G-Core/terraform-provider-gcore/commit/9d5f8e44e53d0b5c1d5530f11b3b3f84ccc2b915))
* **terraform:** regenerate from custom templates ([03257cc](https://github.com/G-Core/terraform-provider-gcore/commit/03257cc22510c5c9a8eae5efc0258070dff15318))
* **terraform:** regenerate from custom templates ([6d3ad43](https://github.com/G-Core/terraform-provider-gcore/commit/6d3ad43e936fa3b0503fbee101c79764ef76b418))


### Refactors

* **cloud:** poll network update task in cloud_network resource ([dad1b50](https://github.com/G-Core/terraform-provider-gcore/commit/dad1b50e6e1bc1faed2b1005ce2bbb496ab01100))

## [2.0.0-alpha.14](https://github.com/G-Core/terraform-provider-gcore/compare/v2.0.0-alpha.13...v2.0.0-alpha.14) (2026-07-22)


### Features

* **cdn:** add origin shielding locations terraform data source ([9e13dbe](https://github.com/G-Core/terraform-provider-gcore/commit/9e13dbe1c62460f759e1f501703777c6729982c6))
* **cloud:** add gcore_cloud_volume_snapshot resource and data sources ([ebf7814](https://github.com/G-Core/terraform-provider-gcore/commit/ebf7814d78606df227a845713a61424de32d815c))
* **cloud:** enable terraform target for volume_snapshots ([08f9d8f](https://github.com/G-Core/terraform-provider-gcore/commit/08f9d8f5deebc411972534d26d304aeb0ced1dd8))
* **cloud:** expose bare metal images as a terraform data source ([ef602e3](https://github.com/G-Core/terraform-provider-gcore/commit/ef602e3f1bdcdd7b903b6a367f76774808fd3c69))


### Bug Fixes

* **cdn:** use renamed ShieldingLocation service in origin shielding test ([ab8d7d3](https://github.com/G-Core/terraform-provider-gcore/commit/ab8d7d379ebdb70ee41abb8fd232b8fe3e5313fd))
* **cloud:** remove inline listeners from the load balancer resource ([5f56d62](https://github.com/G-Core/terraform-provider-gcore/commit/5f56d6288ba703f8b9c92caedec9725418c4ab68))
* **cloud:** revert non-target-scoped listeners removeProperties transform ([8b7fc49](https://github.com/G-Core/terraform-provider-gcore/commit/8b7fc494bffd22adc798eb9f618a32e0241530f7))


### Documentation

* **terraform:** regenerate from custom templates ([7408bb3](https://github.com/G-Core/terraform-provider-gcore/commit/7408bb3bb42bb38d9174ca291a246b680eeabdb9))
* **terraform:** regenerate from custom templates ([719b5f4](https://github.com/G-Core/terraform-provider-gcore/commit/719b5f4ad415b28a4235b9bc0b448875520e2858))
* **terraform:** regenerate from custom templates ([a4e5e45](https://github.com/G-Core/terraform-provider-gcore/commit/a4e5e45bd389ac9df027f7c1dd8f2892640e268e))
* **terraform:** regenerate from custom templates ([0a5eef2](https://github.com/G-Core/terraform-provider-gcore/commit/0a5eef24f36c77e09fb1a9c602de388bb73bf3c0))
* **terraform:** regenerate from custom templates ([cfc2317](https://github.com/G-Core/terraform-provider-gcore/commit/cfc231749b10b68b3410818c808cc4e18ca1450a))
* **terraform:** regenerate from custom templates ([30e08e7](https://github.com/G-Core/terraform-provider-gcore/commit/30e08e70ea91cf19ed2538283f11c2bb6f15b8b9))

## [2.0.0-alpha.13](https://github.com/G-Core/terraform-provider-gcore/compare/v2.0.0-alpha.12...v2.0.0-alpha.13) (2026-07-16)


### ⚠ BREAKING CHANGES

* **fastedge:** remove unsupported resource fields
* **cdn:** recursive metrics response; optional logs-uploader target configs
* **streaming:** consolidate AI task creation and restructure video schemas

### Features

* **cdn:** add resource list filters and paginated list response models ([92751f2](https://github.com/G-Core/terraform-provider-gcore/commit/92751f28c84bed0b9a49d5f0161b78ab7b95ff11))
* **cdn:** add support for CDN presets and applied presets ([01b4ca2](https://github.com/G-Core/terraform-provider-gcore/commit/01b4ca2bc1689fe7441a8eb042dc5caf75e17c25))
* **cdn:** recursive metrics response; optional logs-uploader target configs ([f4a1219](https://github.com/G-Core/terraform-provider-gcore/commit/f4a12198ad7965d9e15da1020312529196d64261))
* **cdn:** support logs uploader targets in Terraform ([f43bb5b](https://github.com/G-Core/terraform-provider-gcore/commit/f43bb5b28379571c38ea3d9d47994f2f34a97e2f))
* **client:** set Gcore-convention User-Agent header ([cd3096d](https://github.com/G-Core/terraform-provider-gcore/commit/cd3096da27ea44fa9726a3f360e0dcf7bcb25421))
* **cloud:** enable list method for volume_snapshots ([a10747c](https://github.com/G-Core/terraform-provider-gcore/commit/a10747cbc08842701a52e312e9cd16900b464197))
* **security:** add event log detail endpoint ([cea87b1](https://github.com/G-Core/terraform-provider-gcore/commit/cea87b17b210e902d594cf3c7c1b2cdce9b8e027))
* **streaming:** consolidate AI task creation and restructure video schemas ([482fb9d](https://github.com/G-Core/terraform-provider-gcore/commit/482fb9d61a5425139b4d57dcde53d38fd1269bed))
* **waap:** add order_by to analytics stats and length limits to filter suggestions ([5838806](https://github.com/G-Core/terraform-provider-gcore/commit/58388062b19eac3881f5b1cfdc96981e11da27fb))


### Bug Fixes

* **cdn:** logs uploader target sensitive fields + acceptance tests ([b25f335](https://github.com/G-Core/terraform-provider-gcore/commit/b25f3356c0dc71b7657f12dcb10cc118f7b16b30))
* **cloud_load_balancer:** resolve pool healthmonitor update failures and plan drift ([1f8043d](https://github.com/G-Core/terraform-provider-gcore/commit/1f8043d130280dc0199eb72fba12c552e38fa501))
* **cloud:** handle unknown collections in plan-time validators and plan modifiers ([3432c3c](https://github.com/G-Core/terraform-provider-gcore/commit/3432c3c56393a086092c857353227ce59ce45469))
* **cloud:** make load balancer inline listeners create-only in terraform ([ce62d6c](https://github.com/G-Core/terraform-provider-gcore/commit/ce62d6c12390efecd75b916bfacd472e43ea33e9))
* **fastedge:** remove unsupported resource fields ([8e482c2](https://github.com/G-Core/terraform-provider-gcore/commit/8e482c2baeddfb0a87a4deeffc28e503c6a48590))


### Chores

* **cloud:** update cloud OpenAPI spec ([8c61892](https://github.com/G-Core/terraform-provider-gcore/commit/8c61892f62483ccce6e49d1e7910c9f2cae6d7ba))
* **fastedge:** update fastedge OpenAPI spec ([6c8e8b0](https://github.com/G-Core/terraform-provider-gcore/commit/6c8e8b030c18faa22c90975959fe262622c89381))
* reseal custom code from G-Core/terraform-provider-gcore-staging@3432c3c56393a086092c857353227ce59ce45469 ([4c2955d](https://github.com/G-Core/terraform-provider-gcore/commit/4c2955d1b6b1039332b105c48914c87344e05c68))
* **storage:** add admin bucket search response schemas ([7b05091](https://github.com/G-Core/terraform-provider-gcore/commit/7b050914f0ad742f1c4dace877b95672bbfb29f8))
* unlink gcore-go-staging ([b6453a1](https://github.com/G-Core/terraform-provider-gcore/commit/b6453a1c5c25c0daea1fffd4bdb6512ae7b7ddac))
* **waap:** update waap OpenAPI spec ([95bd2fe](https://github.com/G-Core/terraform-provider-gcore/commit/95bd2fe5fc6f005245556c1eadda5c16269e3cb4))


### Documentation

* **agents:** update agent guidelines for current codegen flow ([d394273](https://github.com/G-Core/terraform-provider-gcore/commit/d394273635242d1003f0f31e057129aa548dd7cc))
* **terraform:** regenerate from custom templates ([74f7a8e](https://github.com/G-Core/terraform-provider-gcore/commit/74f7a8e27568a3b387bc4a76ec0cd1fb638c678b))
* **terraform:** regenerate from custom templates ([8c6ba6a](https://github.com/G-Core/terraform-provider-gcore/commit/8c6ba6a72d88b41e15e520e55f4ddd08557183d7))
* **terraform:** regenerate from custom templates ([2dad31a](https://github.com/G-Core/terraform-provider-gcore/commit/2dad31a9ca1a8e9ec1c6922a627a82d7b5477180))


### Refactors

* **cdn:** remove redundant no-op check in logs uploader policy ([a9d0ba1](https://github.com/G-Core/terraform-provider-gcore/commit/a9d0ba10a3e0561b88fa618b08adae8f1311e935))

## [2.0.0-alpha.12](https://github.com/G-Core/terraform-provider-gcore/compare/v2.0.0-alpha.11...v2.0.0-alpha.12) (2026-07-06)


### ⚠ BREAKING CHANGES

* **cloud:** make url write-only in gpu virtual image

### Features

* **cdn:** add gcore_cdn_origin_shielding resource + tests + docs (GCLOUD2-22622) ([#26](https://github.com/G-Core/terraform-provider-gcore/issues/26)) ([dd44ac7](https://github.com/G-Core/terraform-provider-gcore/commit/dd44ac74b122a65b14937acadc3a97db86f395b0))
* **cloud:** support gcore_cloud_quota data source ([69295b1](https://github.com/G-Core/terraform-provider-gcore/commit/69295b120869d672dc3285944cf85ad989393118))
* **terraform:** expose gcore_cdn_origin_shielding ([5d56043](https://github.com/G-Core/terraform-provider-gcore/commit/5d560435d012200a7106a0f68397e0b65c1f8219))


### Bug Fixes

* **cloud:** make url write-only in gpu virtual image ([0e1f9ea](https://github.com/G-Core/terraform-provider-gcore/commit/0e1f9ea58d0ac767f87fcd5e6c851773bba61a5e))

## [2.0.0-alpha.11](https://github.com/G-Core/terraform-provider-gcore/compare/v2.0.0-alpha.10...v2.0.0-alpha.11) (2026-07-01)


### ⚠ BREAKING CHANGES

* **waap:** JA4 support, multi-value analytics filters, exclusion filters
* **cloud:** refresh cloud OpenAPI spec to latest upstream

### Features

* **cloud:** refresh cloud OpenAPI spec to latest upstream ([36093c7](https://github.com/G-Core/terraform-provider-gcore/commit/36093c77f1c1fd9683efce10a79cecfb20141f94))
* **streaming:** add srt_passphrase for encrypted SRT PUSH ingest ([07658b9](https://github.com/G-Core/terraform-provider-gcore/commit/07658b9f578fcc67fb3c99c71868c3ba3322d0ca))
* **waap:** JA4 support, multi-value analytics filters, exclusion filters ([c83878b](https://github.com/G-Core/terraform-provider-gcore/commit/c83878b9d84dbedbb70da90b3089463657a5ad82))


### Chores

* bootstrap product specs and reformat openapi.yml ([e684121](https://github.com/G-Core/terraform-provider-gcore/commit/e684121a627076a08d977f48884c82737020628c))
* gitignore and untrack .idea/ ([cb4e763](https://github.com/G-Core/terraform-provider-gcore/commit/cb4e7636e530f4da8eef89f9dcac71bdc7d85798))
* remove replace directive in go.mod and bump gcore-go to v0.50.0 ([0f1c441](https://github.com/G-Core/terraform-provider-gcore/commit/0f1c4418f80287b3a0f76e721d1dace8131e0271))


### Documentation

* **terraform:** regenerate from custom templates ([a2bb3ef](https://github.com/G-Core/terraform-provider-gcore/commit/a2bb3efc247ab31481ecf8434820d5b3b5a4d544))
* **terraform:** regenerate from custom templates ([5ef4952](https://github.com/G-Core/terraform-provider-gcore/commit/5ef4952f2c52594b474069f8912309eca8fbc98f))
* **terraform:** regenerate from custom templates ([3b5bb5c](https://github.com/G-Core/terraform-provider-gcore/commit/3b5bb5cdc97764724d8d45e496a013736b9acebb))

## [2.0.0-alpha.10](https://github.com/G-Core/terraform-provider-gcore/compare/v2.0.0-alpha.9...v2.0.0-alpha.10) (2026-06-24)


### Features

* **cdn:** support gcore_cdn_client_config data source ([492b067](https://github.com/G-Core/terraform-provider-gcore/commit/492b067828efc50a747192a604cfb5cbcdd9199f))
* **cdn:** support logs uploader configs in Terraform ([4a5dafb](https://github.com/G-Core/terraform-provider-gcore/commit/4a5dafbcb7faef5851fb799845f4f72c8d597864))
* **cdn:** support logs uploader policies in Terraform ([8464408](https://github.com/G-Core/terraform-provider-gcore/commit/846440832de7bba1bb7215be2785d3675c798fb2))


### Bug Fixes

* **cdn:** drift fixes + acceptance tests for logs uploader config ([6ed291b](https://github.com/G-Core/terraform-provider-gcore/commit/6ed291bf09446bc77b05786c183f4bfce2e5071b))
* **cdn:** drift/patch fixes + acceptance tests for logs uploader policy ([25c23f5](https://github.com/G-Core/terraform-provider-gcore/commit/25c23f5e4f5c94513fd827c46fc54e82402c055f))


### Documentation

* **terraform:** regenerate from custom templates ([d6e4e28](https://github.com/G-Core/terraform-provider-gcore/commit/d6e4e28b9f223b93abca59f547469979f897649f))

## [2.0.0-alpha.9](https://github.com/G-Core/terraform-provider-gcore/compare/v2.0.0-alpha.8...v2.0.0-alpha.9) (2026-06-23)


### Features

* initial stlc build ([bde9f8d](https://github.com/G-Core/terraform-provider-gcore/commit/bde9f8d5ffb79712bd7c97ae49c361af32a58426))


### Bug Fixes

* drop generated scripts/mock from custom-code seal ([d455c47](https://github.com/G-Core/terraform-provider-gcore/commit/d455c473cd93c13367230cf37454955345ad24ba))
* drop generated scripts/mock from custom-code seal ([663416e](https://github.com/G-Core/terraform-provider-gcore/commit/663416e6b53911b3796280c0940e9a30c0a6dee4))


### Reverts

* "chore: change description" ([13d3d8c](https://github.com/G-Core/terraform-provider-gcore/commit/13d3d8c5e30480aab004e3281d601af409dea32d))
* "chore: change description" ([108a62d](https://github.com/G-Core/terraform-provider-gcore/commit/108a62d7c8c3f273fbf731bbf19ee4aad97cc51b))


### Chores

* change description ([7193383](https://github.com/G-Core/terraform-provider-gcore/commit/7193383647c331c5121c941ac008b4b5bb00fac7))
* change description ([3367faa](https://github.com/G-Core/terraform-provider-gcore/commit/3367faa54d7e974bf98008121242d45decc56ed7))
* **release:** seed release-please manifest to 2.0.0-alpha.8 ([91a951d](https://github.com/G-Core/terraform-provider-gcore/commit/91a951d211e22c4498e414ab14b1f5e7d23b7fa2))
* reseal custom code from G-Core/terraform-provider-gcore-staging@91a951d211e22c4498e414ab14b1f5e7d23b7fa2 ([aa578fa](https://github.com/G-Core/terraform-provider-gcore/commit/aa578fa4cbaa168348467eb23f342159cf5050fe))


### Documentation

* **terraform:** regenerate from custom templates ([ac368bb](https://github.com/G-Core/terraform-provider-gcore/commit/ac368bb3860faca471a01fa84ad357db5fcceedc))
* **terraform:** regenerate from custom templates ([ca66193](https://github.com/G-Core/terraform-provider-gcore/commit/ca66193b8915ee00f57019b28eb169de5cb335ca))
* **terraform:** regenerate from custom templates ([f0aeaf3](https://github.com/G-Core/terraform-provider-gcore/commit/f0aeaf3bc1a6eb8ec3a9880903ca9b2d50f44e63))
* **terraform:** regenerate from custom templates ([bb6fd42](https://github.com/G-Core/terraform-provider-gcore/commit/bb6fd42c1f002fc42b8ae2966956c783a2a041cd))
* **terraform:** regenerate from custom templates ([41329b0](https://github.com/G-Core/terraform-provider-gcore/commit/41329b074904bba6b7d2f9f20c92ef02c650c3d8))
* **terraform:** regenerate from custom templates ([d0f52ad](https://github.com/G-Core/terraform-provider-gcore/commit/d0f52ad5fc57735d9ff30fc920fe0e4f1cec7406))

## 2.0.0-alpha.8 (2026-05-20)

Full Changelog: [v2.0.0-alpha.7...v2.0.0-alpha.8](https://github.com/G-Core/terraform-provider-gcore/compare/v2.0.0-alpha.7...v2.0.0-alpha.8)

### Features

* **api:** aggregated API specs update ([8b7fe0f](https://github.com/G-Core/terraform-provider-gcore/commit/8b7fe0fabeab76ece247fa9b6213dd09e956609a))
* **api:** aggregated API specs update ([1cadea6](https://github.com/G-Core/terraform-provider-gcore/commit/1cadea6ea20def44547491858223bf4241289f79))
* **api:** feat(storage): support sftp storage in Terraform ([6826111](https://github.com/G-Core/terraform-provider-gcore/commit/6826111b8f69795380fcffe87c53c2a5baf3fb64))
* **api:** feat(storage): support TF for object storages ([#267](https://github.com/G-Core/terraform-provider-gcore/issues/267)) ([b64bd33](https://github.com/G-Core/terraform-provider-gcore/commit/b64bd332e300b1e6c835879c84310e4b1105a5a2))
* **storage:** support sftp storage in Terraform ([8357ced](https://github.com/G-Core/terraform-provider-gcore/commit/8357cedc7b0f802f7f7d92788a860d2f1f54864b))
* **storage:** support TF for buckets ([2c2618d](https://github.com/G-Core/terraform-provider-gcore/commit/2c2618d30c3d361c75f4b1fc6b41632fd28e4655))
* **storage:** support TF for object storages ([603c7f1](https://github.com/G-Core/terraform-provider-gcore/commit/603c7f1606fec8491c7be3aeff2bb5a5dd6de84f))
* **storage:** use polling methods in sftp storage resource ([f43156b](https://github.com/G-Core/terraform-provider-gcore/commit/f43156b4ac58b939c9b05824a3f6ba6813973fc5))


### Bug Fixes

* **cloud:** eliminate import type drift for subnet for cloud_reserved_fixed_ip ([ebce7a4](https://github.com/G-Core/terraform-provider-gcore/commit/ebce7a48dde4a2571aac69dc66b6c40505a8bcaf))
* **storage:** bucket null-clear + drift-free reads ([04108ac](https://github.com/G-Core/terraform-provider-gcore/commit/04108acd2c567cb127b6fa84e1d9e8ea8382725b))
* **storage:** use NewAndPoll/DeleteAndPoll for gcore_storage_object_storage ([bd9f89c](https://github.com/G-Core/terraform-provider-gcore/commit/bd9f89c8b70aa87eed1f64886270ba51539279d1))
* **waap:** read-after-write for PATCH 204, ImportState, UseStateForUnknown ([009a81d](https://github.com/G-Core/terraform-provider-gcore/commit/009a81dc2fe50ee9dd84d98c80db48f178b87c30))


### Chores

* bump version in index.md ([00bf9ed](https://github.com/G-Core/terraform-provider-gcore/commit/00bf9ed86ed8f0d63619c9c4e46b0775d3e2225e))
* **deps:** bump terraform-plugin-sdk/v2 to v2.40.1 ([4702a38](https://github.com/G-Core/terraform-provider-gcore/commit/4702a38e5a89338a8db7b71657518c2f472dff15))
* update terraform-plugin-framework to v1.19.0 ([2ba8f53](https://github.com/G-Core/terraform-provider-gcore/commit/2ba8f53e3d7103f975787d6354c3aedd4c389676))
* update terraform-plugin-framework to v1.19.0 ([d55613a](https://github.com/G-Core/terraform-provider-gcore/commit/d55613a6d8010a2bbb251744ab4559270e85e459))


### Documentation

* fix line break in warning block of index page ([60a19dd](https://github.com/G-Core/terraform-provider-gcore/commit/60a19dd4cc299e9a854342017f2ed677711513ee))

## 2.0.0-alpha.7 (2026-05-13)

Full Changelog: [v2.0.0-alpha.6...v2.0.0-alpha.7](https://github.com/G-Core/terraform-provider-gcore/compare/v2.0.0-alpha.6...v2.0.0-alpha.7)

### Features

* **api:** aggregated API specs update ([0b4cf22](https://github.com/G-Core/terraform-provider-gcore/commit/0b4cf2243b76cf7f6f16db0e6071528efa61d15a))
* **api:** aggregated API specs update ([886c08b](https://github.com/G-Core/terraform-provider-gcore/commit/886c08bc3b1d2451b7f84d063ed78e6c27a29c20))
* **api:** aggregated API specs update ([7ff2013](https://github.com/G-Core/terraform-provider-gcore/commit/7ff2013b6b50a626e74af36c42beb5011f66bda4))
* **api:** aggregated API specs update ([28e7950](https://github.com/G-Core/terraform-provider-gcore/commit/28e7950371dc059b8de6c23447dfb5339d206fce))
* **api:** aggregated API specs update ([4da4fd7](https://github.com/G-Core/terraform-provider-gcore/commit/4da4fd7c3565a263f153d98e147a39ed080cc14d))
* **api:** api update ([72c895c](https://github.com/G-Core/terraform-provider-gcore/commit/72c895c858aa77f259367c8d6b2f7f4f48db7b90))
* **cdn:** implement update logic and tests for cdn_trusted_ca_certificate ([557afa0](https://github.com/G-Core/terraform-provider-gcore/commit/557afa083ea2124b527090e2e2bff9066f58b4cd))
* **storage:** support storage access keys resource in Terraform ([2095daf](https://github.com/G-Core/terraform-provider-gcore/commit/2095dafb0ff7c17aaff1d9deedd85054a72708c9))
* **storage:** support storage access keys resource in Terraform ([d74982b](https://github.com/G-Core/terraform-provider-gcore/commit/d74982b6962eae3a731a1cc5d2262bd922e91bf7))


### Bug Fixes

* **cdn:** drop static s3_auth_type default to unblock fastedge origins ([0b67a6b](https://github.com/G-Core/terraform-provider-gcore/commit/0b67a6ba04407a278ba21df9f9c75dec20892251))
* **cloud:** revert AndPoll workarounds for gpu baremetal cluster image ([2b293a3](https://github.com/G-Core/terraform-provider-gcore/commit/2b293a3472493fe4af4f52b4edc0df5247f7f5ac))
* **cloud:** router schema, import, and PATCH-body fixes ([b83f2db](https://github.com/G-Core/terraform-provider-gcore/commit/b83f2db5581ce889f88042fa410e3a3b5d4f25fa))
* **cloud:** use UpdateAndPoll for router update ([9ef6e89](https://github.com/G-Core/terraform-provider-gcore/commit/9ef6e89e61a8e1d7887284dec51f851b1694d9aa))


### Chores

* **client:** rename cloud_polling_* opts to polling_* ([030c2a9](https://github.com/G-Core/terraform-provider-gcore/commit/030c2a907564e174a90f65696868111343e9be80))
* go mod tidy ([0e37a2a](https://github.com/G-Core/terraform-provider-gcore/commit/0e37a2ad938bee071ab00a6fb7e8e2ff25d2c5fe))
* **internal:** codegen related update ([3f0c3c6](https://github.com/G-Core/terraform-provider-gcore/commit/3f0c3c658aea4f454134b4949c085fdccf8f5949))
* mark as pre-release based on semver tag ([7e52465](https://github.com/G-Core/terraform-provider-gcore/commit/7e5246565ab80131f6f3af8710e55cd056307f98))
* relax /release skill blocking when fossa checks fail in CI ([f557a3a](https://github.com/G-Core/terraform-provider-gcore/commit/f557a3a16101278931c14e376db9498dbc56a67a))


### Documentation

* improve provider warning tone on registry page ([1752b0c](https://github.com/G-Core/terraform-provider-gcore/commit/1752b0cb8b8cabd3799a6ce6d699cd921513b99b))

## 2.0.0-alpha.6 (2026-04-27)

Full Changelog: [v2.0.0-alpha.5...v2.0.0-alpha.6](https://github.com/G-Core/terraform-provider-gcore/compare/v2.0.0-alpha.5...v2.0.0-alpha.6)

### Features

* **storage:** support Terraform for ssh keys ([07f24d5](https://github.com/G-Core/terraform-provider-gcore/commit/07f24d5692307ebd4f448cb05288029873d9d5cd))
* **storage:** support TF for ssh keys ([6d73f7f](https://github.com/G-Core/terraform-provider-gcore/commit/6d73f7fa4fd7759b7d3fa02b9ecbf601c6a3c9a1))


### Chores

* add local tmpfile directory ([ec36738](https://github.com/G-Core/terraform-provider-gcore/commit/ec367383085c63d0c34c94acd8ff3e3b648cab27))

## 2.0.0-alpha.5 (2026-04-22)

Full Changelog: [v2.0.0-alpha.4...v2.0.0-alpha.5](https://github.com/G-Core/terraform-provider-gcore/compare/v2.0.0-alpha.4...v2.0.0-alpha.5)

### Features

* **api:** aggregated API specs update ([c5d3ae8](https://github.com/G-Core/terraform-provider-gcore/commit/c5d3ae80474e6891ea6f8e2e23014c6387b5630a))
* **api:** aggregated API specs update ([632cb5f](https://github.com/G-Core/terraform-provider-gcore/commit/632cb5f4a56b6f0e412640ce92d5fb8fef1cd16d))
* **api:** aggregated API specs update ([aa1747b](https://github.com/G-Core/terraform-provider-gcore/commit/aa1747ba34d1282036385d21cfc137d1b645d18a))
* **storage:** support Terraform generation for locations ([c76341a](https://github.com/G-Core/terraform-provider-gcore/commit/c76341a0e7ff1185a10a048b2b956c48795b77d3))


### Bug Fixes

* **cdn:** remove bot_protection from schema and regenerate docs ([1779b52](https://github.com/G-Core/terraform-provider-gcore/commit/1779b52011645fd5867ea55dd5e52f0204f94398))
* **cdn:** remove request_limiter from cdn_resource, cdn_resource_rule, and cdn_rule_template ([1785476](https://github.com/G-Core/terraform-provider-gcore/commit/17854768788517b99a7bb64117aa5f9566d3e7dd))
* **cloud:** fix security_group import drift and tag handling ([94725d8](https://github.com/G-Core/terraform-provider-gcore/commit/94725d87a4bfe458aa5036e4ee9dcd1ed085ef12))
* **cloud:** floating_ip preserve unknown plan when port_id references a computed attribute ([8381a7c](https://github.com/G-Core/terraform-provider-gcore/commit/8381a7c80f0d24f34f235f1d1be4a4614961f5f1))
* **tests:** update hc-install to fix PGP key mismatch ([fa16cbd](https://github.com/G-Core/terraform-provider-gcore/commit/fa16cbd960c08a65da8cc4997f3f4bc5cc30fbce))


### Chores

* **internal:** more robust bootstrap script ([a8dc042](https://github.com/G-Core/terraform-provider-gcore/commit/a8dc04269ed33f29ae81a6fdd405fed0c2b688a7))
* **tests:** bump steady to v0.22.1 ([7622522](https://github.com/G-Core/terraform-provider-gcore/commit/76225229a9f0cbe7afa1f2464593b3893cbf31c7))


### Documentation

* **cloud:** add baremetal server with floating IP example ([cf8c167](https://github.com/G-Core/terraform-provider-gcore/commit/cf8c16733ebe70c470de0a0c20d5297b9fa89df7))

## 2.0.0-alpha.4 (2026-04-17)

Full Changelog: [v2.0.0-alpha.3...v2.0.0-alpha.4](https://github.com/G-Core/terraform-provider-gcore/compare/v2.0.0-alpha.3...v2.0.0-alpha.4)

### Features

* add per-resource api permissions to schema description ([fe2ef35](https://github.com/G-Core/terraform-provider-gcore/commit/fe2ef3539059262ec0f5ef34d3430b97e2cd9318))
* **api:** aggregated API specs update ([3a7edbb](https://github.com/G-Core/terraform-provider-gcore/commit/3a7edbb756a95c4cde4121c142343ef53dbce400))
* **api:** aggregated API specs update ([5cca998](https://github.com/G-Core/terraform-provider-gcore/commit/5cca9989fb646cca3fe2add7135fd9ada16b25ee))
* **api:** aggregated API specs update ([e29876a](https://github.com/G-Core/terraform-provider-gcore/commit/e29876a8e8ce79aa3c8260de0c935609d358254d))
* **api:** aggregated API specs update ([5e9437f](https://github.com/G-Core/terraform-provider-gcore/commit/5e9437f8ff350b375fde3adedb8b827794641ff0))
* **api:** aggregated API specs update ([88f1919](https://github.com/G-Core/terraform-provider-gcore/commit/88f1919fd51eaa4930d99e6791ffd349ac2a9484))
* **api:** aggregated API specs update ([a3837f4](https://github.com/G-Core/terraform-provider-gcore/commit/a3837f4d7d7a075b095e82f1753787cddd32e298))
* **api:** aggregated API specs update ([8c9baaa](https://github.com/G-Core/terraform-provider-gcore/commit/8c9baaa25b48963842f5e21bdcb9d9bbf9aa8fbb))
* **api:** aggregated API specs update ([16692ef](https://github.com/G-Core/terraform-provider-gcore/commit/16692ef28abb3f86dd934084e3b014c7377a091c))
* **api:** aggregated API specs update ([2fd8a29](https://github.com/G-Core/terraform-provider-gcore/commit/2fd8a2920732b014c98c7e73cf3f2bfa18d130b6))
* **api:** aggregated API specs update ([3187470](https://github.com/G-Core/terraform-provider-gcore/commit/3187470a92e1efc60b376beda978f278587cc13e))
* **api:** aggregated API specs update ([1837170](https://github.com/G-Core/terraform-provider-gcore/commit/18371707f6f1bb4544f9bdcd6c1c529e29c12235))
* **api:** api update ([4d81d0a](https://github.com/G-Core/terraform-provider-gcore/commit/4d81d0aa7c53aab279875100c87fb360b07128d1))
* **api:** feat(cli): add x-stainless-skip for limit/offset parameters in CLI target ([d34a7e0](https://github.com/G-Core/terraform-provider-gcore/commit/d34a7e0983268ed3b48a694e392e8e5aaa31d16c))
* **api:** fix: skip offset parameter only for cli, not terraform ([f35645a](https://github.com/G-Core/terraform-provider-gcore/commit/f35645a1cbd67eefc73dc32f24d2b05059025908))
* **api:** fix(cdn): harmonize pagination across CDN list endpoints ([29cd2d9](https://github.com/G-Core/terraform-provider-gcore/commit/29cd2d9a81b4e29f98d15c0538757d2316baf52f))
* **cdn:** add S3 inline origins for origin groups ([aee1680](https://github.com/G-Core/terraform-provider-gcore/commit/aee1680c09f9a6eae1cb5f00026c5c656a929bf7))
* **cloud:** add find_one_by to cloud_region data source ([7d3fcbd](https://github.com/G-Core/terraform-provider-gcore/commit/7d3fcbdbdd40f70c04544cf8d604c9bd8cced13b))


### Bug Fixes

* align cdn_resource_rule data source model tag with schema ([2ac73c9](https://github.com/G-Core/terraform-provider-gcore/commit/2ac73c9777bf796899e2cc512d2ad8e6b8643ffe))
* **cdn:** deactivate cdn_resource_rule before deletion, mark deleted as no_refresh ([ec83f2d](https://github.com/G-Core/terraform-provider-gcore/commit/ec83f2dcec4d2b59a5cbddca0e5e86cb4c5469cb))
* **ci:** add disk cleanup before goreleaser ([976ab43](https://github.com/G-Core/terraform-provider-gcore/commit/976ab4359ad552508c52c300b61ba459489d7ac9))
* **ci:** in custom setup-go, pass through go-version and cache-dependency-path ([a6970f9](https://github.com/G-Core/terraform-provider-gcore/commit/a6970f90830450f5ce798ef985a159050d75035d))
* **cloud:** allow tags to be refreshed ([44b8965](https://github.com/G-Core/terraform-provider-gcore/commit/44b8965ce20afb896aa331036b89ec0c7bcf5166))
* **cloud:** prevent forced replacement of project_id/region_id after import ([1e85cb9](https://github.com/G-Core/terraform-provider-gcore/commit/1e85cb90e6ef60533463b3562d4821f58e439f64))
* **cloud:** restore cloud_k8s_cluster_kubeconfig data source ([032b755](https://github.com/G-Core/terraform-provider-gcore/commit/032b75553ed30bd3c3de23e9f160321a30d460d8))
* **cloud:** restore missing customfield import in cloud_instance_image ([3e1c5b2](https://github.com/G-Core/terraform-provider-gcore/commit/3e1c5b2ad6018155e76dcfd47811df708c29c7af))
* **cloud:** restore params for inference flavors list data source ([70b0109](https://github.com/G-Core/terraform-provider-gcore/commit/70b010998820fa1e161a07d1bacd172daf060b27))
* fall back to main branch if linking fails in CI ([1f6c142](https://github.com/G-Core/terraform-provider-gcore/commit/1f6c1421e102af0613623c67aaed045a13f5e449))
* fix for failing to drop invalid module replace in link script ([add67cf](https://github.com/G-Core/terraform-provider-gcore/commit/add67cf831de25a5d926c844f70235db211c9dbe))
* fix quoting typo ([ccf4b27](https://github.com/G-Core/terraform-provider-gcore/commit/ccf4b27325110b4bbc1cbcb5b9a31500419c4b3f))
* remove jsonencode() requirement for content fields ([f6b926d](https://github.com/G-Core/terraform-provider-gcore/commit/f6b926df5438bdd59f1286cd4cf333cf64ff9c53))
* update custom code for Go SDK v0.41.0 compatibility ([ec863f1](https://github.com/G-Core/terraform-provider-gcore/commit/ec863f156372b899a704a1e015284a3123b74880))


### Chores

* add comment ([1b19948](https://github.com/G-Core/terraform-provider-gcore/commit/1b1994840da9922d53265c2ae97911e5b64ebe05))
* **internal:** codegen related update ([75911d6](https://github.com/G-Core/terraform-provider-gcore/commit/75911d66de2abcb7b69746a819499753a5897969))
* pin go releaser version ([5fc2d04](https://github.com/G-Core/terraform-provider-gcore/commit/5fc2d046cbf1200fe9bc1e7abb34d0219d18b36c))
* regenerate docs ([fd0fe40](https://github.com/G-Core/terraform-provider-gcore/commit/fd0fe409afdc40ca8e78883d10bd048522fe91fc))
* skip shared CDN limit $ref parameter in terraform codegen ([2ccac86](https://github.com/G-Core/terraform-provider-gcore/commit/2ccac86f61c7e2aeac8fb003b2554eb5fde04f18))
* skip shared CDN limit $ref parameter in terraform codegen ([3f9e63c](https://github.com/G-Core/terraform-provider-gcore/commit/3f9e63cf26a2cb8f4afcccc1e2a01559cb16c786))
* **tests:** bump steady to v0.20.1 ([5126625](https://github.com/G-Core/terraform-provider-gcore/commit/5126625b77f16ace6b13d5482f7bf62d581dc116))
* **tests:** bump steady to v0.20.2 ([d17bfc7](https://github.com/G-Core/terraform-provider-gcore/commit/d17bfc7390fc0c67218c82c0b900ad3b81d41fe0))


### Documentation

* clarify provider-level project/region IDs as dev convenience ([9f148a5](https://github.com/G-Core/terraform-provider-gcore/commit/9f148a5d3c4df1ff2bd0dc573c0cbe12a0c13c50))
* update examples ([8562e89](https://github.com/G-Core/terraform-provider-gcore/commit/8562e891578446bffc2a2ee53afb7add7148ab79))

## 2.0.0-alpha.3 (2026-03-30)

Full Changelog: [v2.0.0-alpha.2...v2.0.0-alpha.3](https://github.com/G-Core/terraform-provider-gcore/compare/v2.0.0-alpha.2...v2.0.0-alpha.3)

### Features

* add release workflow skill for provider releases ([2a77358](https://github.com/G-Core/terraform-provider-gcore/commit/2a77358539eceb6a5e79c0559584ecea1e7884e6))
* **api:** aggregated API specs update ([2d16176](https://github.com/G-Core/terraform-provider-gcore/commit/2d161766414a196cb585e62e6f45fe569d5a1eb9))
* **api:** aggregated API specs update ([2c398a8](https://github.com/G-Core/terraform-provider-gcore/commit/2c398a800c88221b2df00fa17030d12fa8557577))
* **api:** aggregated API specs update ([0a61dc7](https://github.com/G-Core/terraform-provider-gcore/commit/0a61dc7cdad7e5a2af7587c1050eab9e80a56471))
* **api:** feat(cdn): enable terraform support for cdn_rule_template ([f492d9a](https://github.com/G-Core/terraform-provider-gcore/commit/f492d9a63dd9139365eb1044595aed4c5d227a05))
* **cdn:** enable terraform support for cdn_rule_template ([3fc2b91](https://github.com/G-Core/terraform-provider-gcore/commit/3fc2b91ef2d1f1c0e978370488c9f50961383bfe))
* **cloud:** add support for Baremetal servers in Terraform ([0e5d1a3](https://github.com/G-Core/terraform-provider-gcore/commit/0e5d1a388c102723511f990f952b668ada8f7ee7))
* **cloud:** add support for Baremetal servers in Terraform ([dc2d54f](https://github.com/G-Core/terraform-provider-gcore/commit/dc2d54fcdf936f0d47839c802b7db88d13650935))
* **cloud:** enable Terraform data source for inference flavors ([6f6d5cf](https://github.com/G-Core/terraform-provider-gcore/commit/6f6d5cf7437117941415b8cfc9e0e1af7b057d39))
* **fastedge:** enable fastedge_template for Terraform ([ae3b638](https://github.com/G-Core/terraform-provider-gcore/commit/ae3b638234493f97318a52e835b805b47a020181))
* **fastedge:** enable fastedge_template for Terraform ([f5fe838](https://github.com/G-Core/terraform-provider-gcore/commit/f5fe8383ae827a67f1adc30574d86ffeb09c339f))


### Bug Fixes

* **cloud:** harden GPU cluster credentials handling ([b4ba5dc](https://github.com/G-Core/terraform-provider-gcore/commit/b4ba5dc2140276fc1d0dee0639169229432817c1))
* **cloud:** remove client_id from cloud project data sources ([1504311](https://github.com/G-Core/terraform-provider-gcore/commit/1504311863d34a21a5959df8f87ea94df3acf734))
* **cloud:** remove ddos_profile from resource and data sources of gcore_cloud_load_balancer ([753bff2](https://github.com/G-Core/terraform-provider-gcore/commit/753bff2e5a2d2b140a1392a7bb8e7465a2eafe42))
* **cloud:** remove dead planNames variable in plan modifier of cloud_k8s_cluster ([c732082](https://github.com/G-Core/terraform-provider-gcore/commit/c7320825053eb7d3716449352a53bd47eaaf0ee9))
* **fastedge:** normalize ImportState response to prevent post-import drift ([453ba77](https://github.com/G-Core/terraform-provider-gcore/commit/453ba778f0db443196c7085d7308c07e71aacedb))
* patch style requests should never send empty json body for objects ([8053c46](https://github.com/G-Core/terraform-provider-gcore/commit/8053c465f5a9e81ce8dbde02bffbf4103f5ebed6))


### Chores

* **internal:** update multipart form array serialization ([fec341f](https://github.com/G-Core/terraform-provider-gcore/commit/fec341face73433749aace59fadcafd2018ae13b))
* **tests:** bump steady to v0.19.6 ([d8f4fc1](https://github.com/G-Core/terraform-provider-gcore/commit/d8f4fc1e5c47ab38e433bb04fb78c911821c88e5))
* **tests:** bump steady to v0.19.7 ([50456eb](https://github.com/G-Core/terraform-provider-gcore/commit/50456eb6f82c4241415943fe62bc301fe25536be))


### Documentation

* update provider version example to 2.0.0-alpha.3 ([3bdb94f](https://github.com/G-Core/terraform-provider-gcore/commit/3bdb94f144c2ec62a1d72af9160560733bd74014))

## 2.0.0-alpha.2 (2026-03-23)

Full Changelog: [v2.0.0-alpha.1...v2.0.0-alpha.2](https://github.com/G-Core/terraform-provider-gcore/compare/v2.0.0-alpha.1...v2.0.0-alpha.2)

### Features

* **api:** aggregated API specs update ([d39c234](https://github.com/G-Core/terraform-provider-gcore/commit/d39c234101c273a9b64de6fd98abd1efc758f663))
* **api:** aggregated API specs update ([bd6b4b5](https://github.com/G-Core/terraform-provider-gcore/commit/bd6b4b5284ce172e6ff00113b07d550fe3c860bd))
* **api:** aggregated API specs update ([f0c436d](https://github.com/G-Core/terraform-provider-gcore/commit/f0c436ddb8c2dd00fe158548e20fdfcb554ca004))
* **api:** aggregated API specs update ([3038dfb](https://github.com/G-Core/terraform-provider-gcore/commit/3038dfb4d47b4fc72a63bc68f927777ff218b934))
* **api:** feat(cdn): enable terraform support for cdn_rule_template ([2b689b0](https://github.com/G-Core/terraform-provider-gcore/commit/2b689b08978d6f5964551e079f757c089652f1f5))
* **api:** feat(cloud): add support for GPU baremetal clusters in Terraform ([b6edc7c](https://github.com/G-Core/terraform-provider-gcore/commit/b6edc7ccdb8b6fbcd5bc02bfc5e3f40425c7a671))
* **api:** Revert "feat(cdn): enable terraform support for cdn_rule_template" ([46bc3ca](https://github.com/G-Core/terraform-provider-gcore/commit/46bc3ca531e9d60a84f82832c28cb57aef04cc01))
* **cdn:** enable terraform support for cdn_rule_template ([303a9c4](https://github.com/G-Core/terraform-provider-gcore/commit/303a9c4ad2d79794ab680a0fbd509b5640077c30))
* **cloud:** add gcore_cloud_k8s_kubeconfig data source ([d003c35](https://github.com/G-Core/terraform-provider-gcore/commit/d003c35fccdee0646c434bbb51efe405599c7f91))
* **cloud:** add support for cloud_projects resource in Terraform ([4b35d5a](https://github.com/G-Core/terraform-provider-gcore/commit/4b35d5a5e230bde3b310d69145dac27de76a06c4))
* **cloud:** add support for cloud_projects resource in Terraform ([21a2be4](https://github.com/G-Core/terraform-provider-gcore/commit/21a2be46834b8ead0916ce718b773ed4d621d0b1))
* **cloud:** add support for GPU baremetal clusters in Terraform ([87b7adb](https://github.com/G-Core/terraform-provider-gcore/commit/87b7adb180370d4dd8290d477458f94268d338e1))
* **cloud:** enable Terraform data source for GPU baremetal clusters ([1612a42](https://github.com/G-Core/terraform-provider-gcore/commit/1612a42875494dfe15e3ffdc27b663f1cafbfa86))
* **cloud:** GPU baremetal cluster full CRUD and update support ([6a9b527](https://github.com/G-Core/terraform-provider-gcore/commit/6a9b527ff8a8c5b3ee463fef7e6e7132163ae666))
* **cloud:** remove create_router field from gcore_cloud_network ([87d1dde](https://github.com/G-Core/terraform-provider-gcore/commit/87d1dde603f3e3eea2aab28564c420f9ee6bcac5))
* **cloud:** remove deprecated timeout_client_data from gcore_cloud_load_balancer_pool ([5a8385d](https://github.com/G-Core/terraform-provider-gcore/commit/5a8385d796a27b6646305bda1cc68cf0d0abdb3e))
* **cloud:** remove deprecated timeout_member_connect and timeout_member_data from gcore_cloud_load_balancer_listener ([99f9be3](https://github.com/G-Core/terraform-provider-gcore/commit/99f9be3567006ae15e11a23a53ce580f8711928c))
* **cloud:** remove reservation block from gcore_cloud_reserved_fixed_ip ([832fbc3](https://github.com/G-Core/terraform-provider-gcore/commit/832fbc3c4cdf1ce7d409488b182b938c54ce6251))
* **cloud:** remove router attachment fields from gcore_cloud_network_subnet ([833ec8c](https://github.com/G-Core/terraform-provider-gcore/commit/833ec8c7776449e4dcc5b61969025126d8102bb8))


### Bug Fixes

* **ci:** gracefully skip SDK link when branch doesn't exist ([b00d880](https://github.com/G-Core/terraform-provider-gcore/commit/b00d880abe38458d5f4e8a9533308bd4ac800484))
* **cloud:** handle unknown values in GPU virtual cluster validators ([4069780](https://github.com/G-Core/terraform-provider-gcore/commit/4069780a5b73221b69e8957dc3468a9b7c0c6de7))
* **cloud:** infer Type field on import to prevent plan diff ([ddb1d7e](https://github.com/G-Core/terraform-provider-gcore/commit/ddb1d7e232ea060319e35996ef72e73cb198ee53))
* **cloud:** support PATCHing tags on gcore_cloud_instance update ([e989285](https://github.com/G-Core/terraform-provider-gcore/commit/e98928575813b5c7875b3b78513c489b8cf218bd))
* **cloud:** use DeleteAndPoll to wait for resource removal ([5539e98](https://github.com/G-Core/terraform-provider-gcore/commit/5539e98efb9abe8b9dfe5b0a2a21a12466f5e15f))
* **cloud:** use Update method for GPU virtual cluster tags ([cf80999](https://github.com/G-Core/terraform-provider-gcore/commit/cf8099979b70ff7cb79f4c3d19fe5411e2540682))
* **cloud:** use UseStateForUnknown for size of cloud_gpu_virtual_cluster_image ([49ba618](https://github.com/G-Core/terraform-provider-gcore/commit/49ba61872c7270c3f3d4656a8c5db5b2f21d927d))
* **dns:** fix update drift, name immutability, add tests for dns_network_mapping ([b08e721](https://github.com/G-Core/terraform-provider-gcore/commit/b08e721eec561a4698aafa4f21cc76ef2a3e9c05))
* **fastedge:** remove id=0 workarounds after API fix ([789a674](https://github.com/G-Core/terraform-provider-gcore/commit/789a6749e53908aef69273dd735f7d03f1056cef))
* **fastedge:** rename path parameters to match updated OpenAPI spec ([3a2115f](https://github.com/G-Core/terraform-provider-gcore/commit/3a2115f6de2409ce3437822e9e292b012efe6dc7))
* **fastedge:** rename path parameters to match updated OpenAPI spec ([cb03da1](https://github.com/G-Core/terraform-provider-gcore/commit/cb03da139183caa25e3a1b9665dae2c57854a237))
* **fastedge:** skip ValidateConfig when binary/template is unknown ([4d459c6](https://github.com/G-Core/terraform-provider-gcore/commit/4d459c61c16ccf14afb5a109ab22c5c63959fd47))
* improve linking behavior when developing on a branch not in the Go SDK ([8d832d5](https://github.com/G-Core/terraform-provider-gcore/commit/8d832d5774840e2b84ef1c18179c2120b347f951))
* improved workflow for developing on branches ([e500cee](https://github.com/G-Core/terraform-provider-gcore/commit/e500ceea19ab7a8a5e78520e4a5534eea316ef55))
* **internal:** fix issue with some nested custom attributes ([8338de4](https://github.com/G-Core/terraform-provider-gcore/commit/8338de454f771800ea61ef742bcf7c32f5c368fa))
* no longer require an API key when building on production repos ([6c3fce5](https://github.com/G-Core/terraform-provider-gcore/commit/6c3fce51b265cfb59558220b286cc4d96a98ba19))


### Reverts

* enable fossa failing on error ([351620c](https://github.com/G-Core/terraform-provider-gcore/commit/351620ca172eb16f31e5ef1fdb91eee19dfe2e3a))


### Chores

* add missing cdn_resource override name in config ([1011ce7](https://github.com/G-Core/terraform-provider-gcore/commit/1011ce7f2956dcabcaffe8af5b47e7d1f371c006))
* add missing cdn_resource override name in config ([b32406a](https://github.com/G-Core/terraform-provider-gcore/commit/b32406af02bb78935ba35ae145258a3a8adcbed8))
* **docs:** update terraform-plugin-docs to v0.24.0 ([21d566a](https://github.com/G-Core/terraform-provider-gcore/commit/21d566a256273a1dd6045d9e61c15fe32e35073a))
* **internal:** codegen related update ([b7bd73d](https://github.com/G-Core/terraform-provider-gcore/commit/b7bd73d63540b89d2aeb1a75c64befde4b73e7f7))
* **internal:** tweak CI branches ([1b6aedf](https://github.com/G-Core/terraform-provider-gcore/commit/1b6aedf09031fe2caee7ace6e3feee49ab287875))
* **internal:** update gitignore ([c01a899](https://github.com/G-Core/terraform-provider-gcore/commit/c01a8994da3a5bc94b525f4da598a8008d73bdc0))
* **tests:** bump steady to v0.19.4 ([722d95f](https://github.com/G-Core/terraform-provider-gcore/commit/722d95f7cde269727344debdf2a8a6f31a359c3b))
* **tests:** bump steady to v0.19.5 ([9da6050](https://github.com/G-Core/terraform-provider-gcore/commit/9da605055603d5b76cf5cf1f68f3b309234a680b))


### Documentation

* add missing import examples for 3 resources ([1603c04](https://github.com/G-Core/terraform-provider-gcore/commit/1603c04dbe02978a2f0e5974ac5f0d27a97b6bf5))
* add support contact disclaimer to provider index ([881b03f](https://github.com/G-Core/terraform-provider-gcore/commit/881b03f45cb78b796fb4c25b67263a52646f9593))
* regenerate index.md from template and fix instance examples ([a6be214](https://github.com/G-Core/terraform-provider-gcore/commit/a6be214c7061b0145bba482feeb5a3f91be9b160))


### Refactors

* **tests:** switch from prism to steady ([699f2fb](https://github.com/G-Core/terraform-provider-gcore/commit/699f2fbb086b94e1834c5e434e96a7b5e13a5b86))

## 2.0.0-alpha.1 (2026-03-09)

Full Changelog: [v0.0.1-alpha.0...v2.0.0-alpha.1](https://github.com/G-Core/terraform-provider-gcore/compare/v0.0.1-alpha.0...v2.0.0-alpha.1)

### ⚠ BREAKING CHANGES

* **api:** change type casing from Cdn* to CDN*
* **cloud:** use create and update v2 endpoints for security groups
* **cloud:** use v2 endpoint for floating IPs updates
* change naming for POST, PUT, PATCH, DELETE models
* **cloud:** restructure to be gpu_virtual.clusters
* **cloud:** replace PUT /cloud/v1/l7policies with PATCH
* **cloud:** rename load balancer pool member methods to create/delete
* **cloud:** k8s references from k8 to k8s

### Features

* add acctest and configurability subagents for opencode ([a519fe5](https://github.com/G-Core/terraform-provider-gcore/commit/a519fe58c09e0089335bf136f41ce58b5c8585b8))
* add acctest skill ([6ad59db](https://github.com/G-Core/terraform-provider-gcore/commit/6ad59db958590dabb3201461cce4a7f8a0de258a))
* add conditional clearing for external_gateway_info to reduce drift ([da4792a](https://github.com/G-Core/terraform-provider-gcore/commit/da4792a911903d4a87f542c554fe9a43c9486746))
* add descriptions for all Terraform-enabled resources ([eec7e06](https://github.com/G-Core/terraform-provider-gcore/commit/eec7e06fd73db2af77fe2431cbc50fa69450c5f3))
* add lefthook pre-commit hooks ([#100](https://github.com/G-Core/terraform-provider-gcore/issues/100)) ([b42a9a7](https://github.com/G-Core/terraform-provider-gcore/commit/b42a9a78e6adc13ff995d7afb6305369a00c84c9))
* add plan-modifiers skill ([fd22c34](https://github.com/G-Core/terraform-provider-gcore/commit/fd22c346cd193fa58996f8ccfd63784115bb72b4))
* **api:** aggregated API specs update ([a1a2d6a](https://github.com/G-Core/terraform-provider-gcore/commit/a1a2d6a6cd704b089450c36c3cbd3004278eb67d))
* **api:** aggregated API specs update ([7f47b1d](https://github.com/G-Core/terraform-provider-gcore/commit/7f47b1db759db41386877868a7ffa78a9545e286))
* **api:** aggregated API specs update ([38e6812](https://github.com/G-Core/terraform-provider-gcore/commit/38e68129413ce791443cf9bbd97f4fc127036718))
* **api:** aggregated API specs update ([1a469f8](https://github.com/G-Core/terraform-provider-gcore/commit/1a469f894bc2c3fc7b8aefd762a581e9e5ae2432))
* **api:** aggregated API specs update ([bd16fae](https://github.com/G-Core/terraform-provider-gcore/commit/bd16fae1b618c2d45a133045b63863772879c07f))
* **api:** aggregated API specs update ([a95b042](https://github.com/G-Core/terraform-provider-gcore/commit/a95b04288838451513b65402ab19d96bee2fe727))
* **api:** aggregated API specs update ([11d6170](https://github.com/G-Core/terraform-provider-gcore/commit/11d61703d98f4ef867cb2bbc21ab4aa7c48cc559))
* **api:** aggregated API specs update ([0379380](https://github.com/G-Core/terraform-provider-gcore/commit/037938037a2c6dd2dba72a774e5909cc80de57ce))
* **api:** aggregated API specs update ([c6091d0](https://github.com/G-Core/terraform-provider-gcore/commit/c6091d0aa9434f18462a7d8e228a8ad4873f0853))
* **api:** aggregated API specs update ([8460e9f](https://github.com/G-Core/terraform-provider-gcore/commit/8460e9fffaeed49c759285639d1436f799a3568a))
* **api:** aggregated API specs update ([123bf47](https://github.com/G-Core/terraform-provider-gcore/commit/123bf4769d4b160288db23cef3e7d5f9858f5704))
* **api:** aggregated API specs update ([94f61c5](https://github.com/G-Core/terraform-provider-gcore/commit/94f61c5302d949b85093cf85baf5b6130f79194c))
* **api:** aggregated API specs update ([df619b9](https://github.com/G-Core/terraform-provider-gcore/commit/df619b9cda3651e889c56989392ba10aac5c5171))
* **api:** aggregated API specs update ([ced4ad4](https://github.com/G-Core/terraform-provider-gcore/commit/ced4ad4058ab7ce52d422d84fba82e09e78694ee))
* **api:** aggregated API specs update ([bfbc3f5](https://github.com/G-Core/terraform-provider-gcore/commit/bfbc3f536d6856b68ce5be364ec2c0faea5f1fa1))
* **api:** aggregated API specs update ([4b4eef7](https://github.com/G-Core/terraform-provider-gcore/commit/4b4eef74f07265febc5037b89fe0fafebbdc0138))
* **api:** aggregated API specs update ([474638d](https://github.com/G-Core/terraform-provider-gcore/commit/474638d2dbb1c9bdcae4f378dc50129abea5ad35))
* **api:** aggregated API specs update ([3669f16](https://github.com/G-Core/terraform-provider-gcore/commit/3669f164d80b00e2742dac2728c5b4cc04583e41))
* **api:** aggregated API specs update ([e999f99](https://github.com/G-Core/terraform-provider-gcore/commit/e999f9995012f912df8791f66287232943148e43))
* **api:** aggregated API specs update ([a93524a](https://github.com/G-Core/terraform-provider-gcore/commit/a93524a72bc3159f1a684769c44a834a2316222d))
* **api:** aggregated API specs update ([83d02fa](https://github.com/G-Core/terraform-provider-gcore/commit/83d02fa40f1b184002461ae8330c556e411c4959))
* **api:** aggregated API specs update ([7b8b82d](https://github.com/G-Core/terraform-provider-gcore/commit/7b8b82d5c4999d166d9e560c96876f8107c2245d))
* **api:** aggregated API specs update ([8098e64](https://github.com/G-Core/terraform-provider-gcore/commit/8098e640753967008f79f820824a4750b28424d4))
* **api:** aggregated API specs update ([114cafb](https://github.com/G-Core/terraform-provider-gcore/commit/114cafb12d76e386e9d91075446c41480637e498))
* **api:** aggregated API specs update ([3faba40](https://github.com/G-Core/terraform-provider-gcore/commit/3faba40a78240faf5d867d369590fdb3cebefc13))
* **api:** aggregated API specs update ([27f553a](https://github.com/G-Core/terraform-provider-gcore/commit/27f553a4ed90c1e4dcb6088e39c18f608d3f87f7))
* **api:** aggregated API specs update ([69be913](https://github.com/G-Core/terraform-provider-gcore/commit/69be9136e1c2327491dbc4280dc5badf661a9231))
* **api:** aggregated API specs update ([35e79cd](https://github.com/G-Core/terraform-provider-gcore/commit/35e79cd35b3a4dff8823850182dae5c873d2aec5))
* **api:** aggregated API specs update ([df14541](https://github.com/G-Core/terraform-provider-gcore/commit/df14541f86c1097cb360794d6cdb4d54699b6332))
* **api:** aggregated API specs update ([73db3a0](https://github.com/G-Core/terraform-provider-gcore/commit/73db3a0ef6c520e0085d9c277e23c7c46594b02c))
* **api:** aggregated API specs update ([6e1e74a](https://github.com/G-Core/terraform-provider-gcore/commit/6e1e74a4a86b6e6668ae3e1924a477c899a69537))
* **api:** aggregated API specs update ([2143572](https://github.com/G-Core/terraform-provider-gcore/commit/2143572a8e49ed7a585453b7f6a61a1d88c17962))
* **api:** aggregated API specs update ([b80cf80](https://github.com/G-Core/terraform-provider-gcore/commit/b80cf80fd98a668117a913216a0efda86dab9ea2))
* **api:** aggregated API specs update ([f4f4c00](https://github.com/G-Core/terraform-provider-gcore/commit/f4f4c00e15745a6aac7779303b0b9cd48640fb54))
* **api:** aggregated API specs update ([72d7ad9](https://github.com/G-Core/terraform-provider-gcore/commit/72d7ad9000b4c6b5b155796536882e05fb8942cc))
* **api:** aggregated API specs update ([b54618c](https://github.com/G-Core/terraform-provider-gcore/commit/b54618cded8e5a45ed275ab949a52d8514bbc70d))
* **api:** aggregated API specs update ([7a34c0b](https://github.com/G-Core/terraform-provider-gcore/commit/7a34c0bb49bd3d3d21b97c6b228b5d3ec6a1159b))
* **api:** aggregated API specs update ([f67dcb2](https://github.com/G-Core/terraform-provider-gcore/commit/f67dcb2e3367069a2ea5f12675197796b4dd860a))
* **api:** aggregated API specs update ([469d17d](https://github.com/G-Core/terraform-provider-gcore/commit/469d17d7535b52d3537bf7af44063343ee2c2e78))
* **api:** aggregated API specs update ([25fe7b6](https://github.com/G-Core/terraform-provider-gcore/commit/25fe7b6177a87979fa718b223c46518e18528f5e))
* **api:** aggregated API specs update ([58bc619](https://github.com/G-Core/terraform-provider-gcore/commit/58bc619bdc7cb16c04608f4c3a73a1290a1df7c4))
* **api:** aggregated API specs update ([d6d3bfe](https://github.com/G-Core/terraform-provider-gcore/commit/d6d3bfede7a129d08b03e1a0f639947578aaabe6))
* **api:** aggregated API specs update ([1629811](https://github.com/G-Core/terraform-provider-gcore/commit/162981136cb73523d383440918c5cb89bbe84456))
* **api:** api update ([800fa27](https://github.com/G-Core/terraform-provider-gcore/commit/800fa27dc1675ad3e1f646910ef562ad77a2d19b))
* **api:** api update ([05d59fd](https://github.com/G-Core/terraform-provider-gcore/commit/05d59fd503c050539c7d579be2f99c2f5396a4db))
* **api:** api update ([c362245](https://github.com/G-Core/terraform-provider-gcore/commit/c362245b76b5d066f7a40e9d2aa278f711c7f407))
* **api:** bump gcore-go SDK dependency ([eeff695](https://github.com/G-Core/terraform-provider-gcore/commit/eeff695c9d1e63f492efc2279737f2540e2de9e7))
* **api:** feat(cdn): enable terraform generation for trusted CA certificates ([#216](https://github.com/G-Core/terraform-provider-gcore/issues/216)) ([f26fc99](https://github.com/G-Core/terraform-provider-gcore/commit/f26fc99627db69aff5f05c7901e970c79aafc031))
* **api:** feat(fastedge): enable TF for apps ([5536489](https://github.com/G-Core/terraform-provider-gcore/commit/5536489c876730bde397f47f317682614bfc7df0))
* **api:** feat(waap): enable terraform generation for waap domains ([#209](https://github.com/G-Core/terraform-provider-gcore/issues/209)) ([a2a0a8b](https://github.com/G-Core/terraform-provider-gcore/commit/a2a0a8b9a9f75acd4d03f4093ff0f37cb952c8c1))
* **api:** manual updates ([6e63441](https://github.com/G-Core/terraform-provider-gcore/commit/6e6344142fee9b75591e68c7234cecce38eec6f9))
* **api:** manual updates ([980633f](https://github.com/G-Core/terraform-provider-gcore/commit/980633fe3ed0390c66b4d9a26d8e80062cf9f7ce))
* **api:** manual updates ([4468400](https://github.com/G-Core/terraform-provider-gcore/commit/44684001219749bb1fc0e402d48f68b66f1a2137))
* **api:** manual updates ([d29d92d](https://github.com/G-Core/terraform-provider-gcore/commit/d29d92d3a711fdcb1e7e55953ae68f7d2f071051))
* **api:** manual updates ([6026123](https://github.com/G-Core/terraform-provider-gcore/commit/6026123200b840bb13f15c7b33c22265954860a2))
* **api:** manual upload of aggregated API specs ([6a638ed](https://github.com/G-Core/terraform-provider-gcore/commit/6a638eddb23494fa3e042cf74b733291e3bb6014))
* **api:** manual upload of aggregated API specs ([7523867](https://github.com/G-Core/terraform-provider-gcore/commit/75238678b63455356c1a719d071c731d81baf6a9))
* **api:** refactor(cdn)!: change type casing from Cdn* to CDN* ([93543ac](https://github.com/G-Core/terraform-provider-gcore/commit/93543acebe5e8f371ec412f88a756b96ea2650d1))
* **api:** revert(cdn): remove client_config subresource ([#207](https://github.com/G-Core/terraform-provider-gcore/issues/207)) ([7adf6a9](https://github.com/G-Core/terraform-provider-gcore/commit/7adf6a9deb517d49db27ecfcf689dc9fb95cc975))
* **api:** trigger build ([8857681](https://github.com/G-Core/terraform-provider-gcore/commit/88576817ab449d8d9b51ea5ef061509ed7d8cdb3))
* **api:** update OpenAPI spec or Stainless config ([77c66aa](https://github.com/G-Core/terraform-provider-gcore/commit/77c66aa29a43bf37e7ceeeada30a3c7bfda8b085))
* **api:** update via SDK Studio ([029e669](https://github.com/G-Core/terraform-provider-gcore/commit/029e669973f3051211b02ceae67433568ff8de45))
* **api:** update via SDK Studio ([af5558f](https://github.com/G-Core/terraform-provider-gcore/commit/af5558ffe028767ae0c9eb8a4c0088b42692bf8e))
* **cdn:** add client_config subresource for terraform ([3d3f959](https://github.com/G-Core/terraform-provider-gcore/commit/3d3f95964c6e04efdcaced716078f456f8786988))
* **cdn:** add custom behaviors for cdn_certificate resource ([#105](https://github.com/G-Core/terraform-provider-gcore/issues/105)) ([fc7346b](https://github.com/G-Core/terraform-provider-gcore/commit/fc7346bcaea8e708f9a75035852a8e3d35d1254e))
* **cdn:** enable terraform for cdn_origingroup ([383474b](https://github.com/G-Core/terraform-provider-gcore/commit/383474bd651044f48effc12401577b397637d0a5))
* **cdn:** enable terraform generation for cdn rules ([9bccb16](https://github.com/G-Core/terraform-provider-gcore/commit/9bccb160b3e6909116662e15104017fdf468ef04))
* **cdn:** enable terraform generation for SSL certificates ([398e4e0](https://github.com/G-Core/terraform-provider-gcore/commit/398e4e09153ea7a307c1f25cd5bda23fa7828230))
* **cdn:** enable terraform generation for trusted CA certificates ([9aaeff5](https://github.com/G-Core/terraform-provider-gcore/commit/9aaeff53161177dc8e9c3b16aed9456f4b84dd44))
* **cdn:** override name for cdn_resource_rule to avoid duplication ([d9260dd](https://github.com/G-Core/terraform-provider-gcore/commit/d9260dd3ebb30733776c613225fcde1d9f348f22))
* **cdn:** override name for cdn_resource_rule to avoid duplication ([#224](https://github.com/G-Core/terraform-provider-gcore/issues/224)) ([5782b27](https://github.com/G-Core/terraform-provider-gcore/commit/5782b27c550205645d5f40022b1202d4c948b13c))
* **cloud_security_group_rule:** implement CRUD with v2 async endpoints ([#131](https://github.com/G-Core/terraform-provider-gcore/issues/131)) ([028bf41](https://github.com/G-Core/terraform-provider-gcore/commit/028bf41097febd56794aa41e4713242a7af2a3c6))
* **cloud:** add custom code for TF file shares and access rules ([b661e27](https://github.com/G-Core/terraform-provider-gcore/commit/b661e27e275cc5da1dbc9f1b5b12ac79170f4aad))
* **cloud:** add full lifecycle management for Terraform k8s clusters ([ce2ba0f](https://github.com/G-Core/terraform-provider-gcore/commit/ce2ba0fe7e1d2aa1123c0c7703c8f7dbe3c0da0a))
* **cloud:** add terraform resource and data source for rrsets ([a7ad415](https://github.com/G-Core/terraform-provider-gcore/commit/a7ad4150ccaaec80e7fc779d4845c7b2fb05395f))
* **cloud:** add terraform support for GPU virtual images ([0246a11](https://github.com/G-Core/terraform-provider-gcore/commit/0246a1121ce04ac7d48742cf0e31c79a23172b5e))
* **cloud:** add terraform support for inference deployment ([9ecd9e5](https://github.com/G-Core/terraform-provider-gcore/commit/9ecd9e5eb5283f40a6473b1543ade9d1a6d0eda0))
* **cloud:** convert cloud_secret payload fields to write-only attributes ([de0aa6e](https://github.com/G-Core/terraform-provider-gcore/commit/de0aa6e052759d7fb090e72d6af8e51eae2e7ae3))
* **cloud:** enable terraform for security group rules (v2) ([6c3be87](https://github.com/G-Core/terraform-provider-gcore/commit/6c3be87704bbcdc3c93da43c2cddca652784e748))
* **cloud:** enable terraform resource for gcore_image ([a8a4a82](https://github.com/G-Core/terraform-provider-gcore/commit/a8a4a82b6135ec22072bc25e494d2a94d82eb703))
* **cloud:** enable TF for file share and file share access rules ([22594f5](https://github.com/G-Core/terraform-provider-gcore/commit/22594f5255eb6c103e815cfcf93b17c55c01ffeb))
* **cloud:** enable tf for GPU virtual clusters ([fd0ea9b](https://github.com/G-Core/terraform-provider-gcore/commit/fd0ea9b896243d2f8f3848819340cbe967a73ca6))
* **cloud:** enable TF for inference registry credentials ([b16da92](https://github.com/G-Core/terraform-provider-gcore/commit/b16da92f375efbc20d611d85ce6cdb7a1f8a864d))
* **cloud:** implement custom gpu virtual cluster resource with drift prevention and import support ([d73b74c](https://github.com/G-Core/terraform-provider-gcore/commit/d73b74ce12048aaf3b9adad83f77786b4c503d04))
* **cloud:** make cloud_instance password a write-only field ([19d5952](https://github.com/G-Core/terraform-provider-gcore/commit/19d5952ac4586d9fd5b3986ce3d079dd64431805))
* **cloud:** make inference secret data fields write-only ([2137e25](https://github.com/G-Core/terraform-provider-gcore/commit/2137e2562581fd8141db80d4ac475951c3712306))
* **cloud:** make password a write-only field ([20af6b5](https://github.com/G-Core/terraform-provider-gcore/commit/20af6b5b3801d4732a0206452520c32ee1806ef9))
* **cloud:** migrate instance resource to use *AndPoll methods ([#35](https://github.com/G-Core/terraform-provider-gcore/issues/35)) ([b40c713](https://github.com/G-Core/terraform-provider-gcore/commit/b40c71331f5810622da49350a3de4672c15a38dd))
* **cloud:** remove ddos_profile from k8s cluster resource and data source ([81e11c8](https://github.com/G-Core/terraform-provider-gcore/commit/81e11c836e381ec3f45096dd0ac68a66984ff567))
* **cloud:** set k8s TF id_property as name ([a46659a](https://github.com/G-Core/terraform-provider-gcore/commit/a46659af0af200f6e66c2bfc392ded2ca897b765))
* **cloud:** use *AndPoll methods for GPU bare metal images ([aeeb7c0](https://github.com/G-Core/terraform-provider-gcore/commit/aeeb7c020d1b6f2093085a0993dc9575d7d955d6))
* **cloud:** use create and update v2 endpoints for security groups ([c941448](https://github.com/G-Core/terraform-provider-gcore/commit/c94144810cd948c6a4a90a7aafbfc7e81c1cb45d))
* **cloud:** use data_wo_version to trigger updates ([030aed0](https://github.com/G-Core/terraform-provider-gcore/commit/030aed0dbd0bd15f7aebc977d36c7e1eb35813fb))
* **cloud:** use Replace method in inference secrets TF updates ([9a34c7e](https://github.com/G-Core/terraform-provider-gcore/commit/9a34c7e7f943a95c5e09d256d4b2a3bd226e49d1))
* **cloud:** use Replace method in registry credentials TF updates ([63ee17a](https://github.com/G-Core/terraform-provider-gcore/commit/63ee17a88087b33e49264ba515b88cb0eea02965))
* **cloud:** use UpdateAndPoll for floating IP updates ([8c38c8a](https://github.com/G-Core/terraform-provider-gcore/commit/8c38c8a55c793a598c9ca76dc83863efbd2f25df))
* **cloud:** use v2 endpoint for floating IPs updates ([56245ad](https://github.com/G-Core/terraform-provider-gcore/commit/56245adfbe5d42e9ca8a8bbb5021aca12b48ed38))
* **dns_zone:** MetaStringType for meta fields, DNSSEC, import ([#114](https://github.com/G-Core/terraform-provider-gcore/issues/114)) ([8df76ab](https://github.com/G-Core/terraform-provider-gcore/commit/8df76ab7923aa4221543b2dfa97fe4d6305c2e06))
* **dns:** add gcore_dns_zone_rrset resource with full CRUD and import support ([#60](https://github.com/G-Core/terraform-provider-gcore/issues/60)) ([9fbf01c](https://github.com/G-Core/terraform-provider-gcore/commit/9fbf01c1fe21851c40f1ded52bff71cf7aef2b0d))
* **dns:** enable terraform code generation for gcore_dns_network_mapping ([8b8dbb1](https://github.com/G-Core/terraform-provider-gcore/commit/8b8dbb12a44140995bd13e64a51abddcf8555951))
* **dns:** enable terraform code generation for gcore_dns_zone ([c382d75](https://github.com/G-Core/terraform-provider-gcore/commit/c382d75d8472d505607d3d8b84ddd817193c0a50))
* **dns:** MetaStringType, update support, import for dns_zone_rrset ([f70568d](https://github.com/G-Core/terraform-provider-gcore/commit/f70568dd962a1451a69f0cb382127e575865b403))
* **dns:** MetaStringType, update support, import for dns_zone_rrset ([#115](https://github.com/G-Core/terraform-provider-gcore/issues/115)) ([a42cea8](https://github.com/G-Core/terraform-provider-gcore/commit/a42cea8412620c79a10691f29bcd97429af83c50))
* **dns:** register DNS data sources in provider ([0dc4d70](https://github.com/G-Core/terraform-provider-gcore/commit/0dc4d70f3f606ed3fa9da42fbf495b4a131c298c))
* **docs:** migrate examples and templates from old provider ([c873c86](https://github.com/G-Core/terraform-provider-gcore/commit/c873c862a145b79035f98d2cbe863cf3e919d9cf))
* **fastedge:** enable fastedge_secret resource generation ([75993a2](https://github.com/G-Core/terraform-provider-gcore/commit/75993a2a7129b0e092d1b6472931b1634f534abf))
* **fastedge:** enable terraform for binaries resource ([9617307](https://github.com/G-Core/terraform-provider-gcore/commit/9617307c1e35f9e49514040c4b97229eca91af6e))
* **fastedge:** enable TF for apps ([b072f0e](https://github.com/G-Core/terraform-provider-gcore/commit/b072f0ed134119ea35792051c8726a08812e8eeb))
* **terraform:** enable fastedge_secret resource generation ([#202](https://github.com/G-Core/terraform-provider-gcore/issues/202)) ([a589e87](https://github.com/G-Core/terraform-provider-gcore/commit/a589e8772447ddeffdbb93dfb59514a4d6f3413a))
* **waap:** enable terraform support for WAAP resources ([11ccd46](https://github.com/G-Core/terraform-provider-gcore/commit/11ccd46adac66ba80008525dfe9f15db682d496c))


### Bug Fixes

* **api:** revert unnecessary changes to additionalProperties ([6ad95d3](https://github.com/G-Core/terraform-provider-gcore/commit/6ad95d30737eda0095124ba6ed346f3ed672d2ce))
* bump gcore-go to v0.26.0 for GPUVirtual support ([084325d](https://github.com/G-Core/terraform-provider-gcore/commit/084325d7e572ec9955527ca049035a0808a2293d))
* **cdn:** fix drift detection for computed fields ([#70](https://github.com/G-Core/terraform-provider-gcore/issues/70)) ([0ddad04](https://github.com/G-Core/terraform-provider-gcore/commit/0ddad04dd04b408b5b7d7043077483cffa4186c1))
* **cdn:** fix drift detection for computed fields ([#82](https://github.com/G-Core/terraform-provider-gcore/issues/82)) ([e7a687c](https://github.com/G-Core/terraform-provider-gcore/commit/e7a687c1be6d118eb5ff2eae50282eb26bc1868b))
* **cdn:** resolve CDN resource drift detection and update serialization issues ([7d899ff](https://github.com/G-Core/terraform-provider-gcore/commit/7d899ff5b759ed9602cb97c8d1631a3fa2543eea))
* **cdn:** update new model names in origin groups tf resource ([dc4eb9b](https://github.com/G-Core/terraform-provider-gcore/commit/dc4eb9bf0f8ee8d9a22337355fecb1927d732167))
* change repo for fossa to G-Core/terraform-provider-gcore ([08fb46a](https://github.com/G-Core/terraform-provider-gcore/commit/08fb46aa7d1e3a38429c380cef72d384779a3e94))
* **client:** mark count in offset pagination as required ([e81c301](https://github.com/G-Core/terraform-provider-gcore/commit/e81c301c63a87ddd33b11a2cdc4585accfdeb1a2))
* **cloud:** add missing json tag to access rule ids ([5611e36](https://github.com/G-Core/terraform-provider-gcore/commit/5611e369bf5c0ba48e89e5ae0bd0f51fa4bfa4ff))
* **cloud:** instance image, use UploadAndPoll and DeleteAndPoll for async operations ([#74](https://github.com/G-Core/terraform-provider-gcore/issues/74)) ([950913f](https://github.com/G-Core/terraform-provider-gcore/commit/950913f21b8ec922ab47532babf4e742a569faa8))
* **cloud:** instance, use UpdateAndPoll for floating IP assign/unassign ([c6e0d20](https://github.com/G-Core/terraform-provider-gcore/commit/c6e0d203194a357606f26c6ff52071a71a3678b8))
* **cloud:** k8s references from k8 to k8s ([d28619b](https://github.com/G-Core/terraform-provider-gcore/commit/d28619b0cbf319c58067eb2e95176d6c615851eb))
* **cloud:** make file share name required in schema ([377c2cd](https://github.com/G-Core/terraform-provider-gcore/commit/377c2cda53375e95d6ac3fffc05bb8eaa350f720))
* **cloud:** remove listeners from LB resource and deprecated timeout fields ([#163](https://github.com/G-Core/terraform-provider-gcore/issues/163)) ([ff40138](https://github.com/G-Core/terraform-provider-gcore/commit/ff40138579b39586a74af69ecb842ea9714dd0ce))
* **cloud:** rename load balancer pool member methods to create/delete ([89f94d0](https://github.com/G-Core/terraform-provider-gcore/commit/89f94d0a3b78391a8f893ce5087f59288ecd83bd))
* **cloud:** replace PUT /cloud/v1/l7policies with PATCH ([6754672](https://github.com/G-Core/terraform-provider-gcore/commit/6754672ba84104fea664167f7f6aa9b522743412))
* **cloud:** restructure to be gpu_virtual.clusters ([7156ede](https://github.com/G-Core/terraform-provider-gcore/commit/7156ede01104a8f6fdc45d969ff78bbae0079c2b))
* **cloud:** use load balancer pool member methods new names ([cc2e1b0](https://github.com/G-Core/terraform-provider-gcore/commit/cc2e1b0e6f6be902054dacf7f0f8a6f3ccd4aa9f))
* compilation of Go SDK call with binary file upload ([300124f](https://github.com/G-Core/terraform-provider-gcore/commit/300124f73fc9cc44d0ff079cd5eb4811dbf77817))
* correct partial route deletion condition and preserve planned routes ([0583bc2](https://github.com/G-Core/terraform-provider-gcore/commit/0583bc254f27cd1e3a1d45bb1fcb41843a2faa96))
* correctly mark a subset of fields shared between create and update calls as required ([1a33b65](https://github.com/G-Core/terraform-provider-gcore/commit/1a33b65ab19dd29cf7ec516a734396d6019506ad))
* datasource timeout schema ([3ff0839](https://github.com/G-Core/terraform-provider-gcore/commit/3ff0839861a71c13e440d4ed2911f06d8600ccbb))
* dedup data source query attributes ([8b16e26](https://github.com/G-Core/terraform-provider-gcore/commit/8b16e262db6b038a63dcadc9cdd686d54103ce45))
* **dns:** add id_property to dns_zone for correct identifier mapping ([2903803](https://github.com/G-Core/terraform-provider-gcore/commit/29038037c0ece104ce0a37221fefb1c22f59725b))
* **dns:** move id_path_param to method level for dns_zone ([c450be8](https://github.com/G-Core/terraform-provider-gcore/commit/c450be8146f42b3b0b5503356261d1b04370d1ad))
* ensure derived request attribute schemas conform to the upstream configurability overrides ([ad847fa](https://github.com/G-Core/terraform-provider-gcore/commit/ad847facfa3bc63933480dddf136341c6cb025bf))
* **fastedge:** add sensitive field handling and force delete ([#94](https://github.com/G-Core/terraform-provider-gcore/issues/94)) ([a98e71e](https://github.com/G-Core/terraform-provider-gcore/commit/a98e71e399c2d19e413b54d07d178d51238d9e47))
* **fastedge:** implement file upload for gcore_fastedge_binary resource ([#84](https://github.com/G-Core/terraform-provider-gcore/issues/84)) ([3ec760c](https://github.com/G-Core/terraform-provider-gcore/commit/3ec760c65c13dc58efb2462bf03fcd6ed9d8daf1))
* **fastedge:** prevent state drift, validate either template or binary, use PUT instead of PATCH for apps ([ffb7e8e](https://github.com/G-Core/terraform-provider-gcore/commit/ffb7e8e7723c85729f3d0beb453abc1e52b9b6e4))
* **fastedge:** remove linting error with temporary workaround ([425c36f](https://github.com/G-Core/terraform-provider-gcore/commit/425c36f207d0a70141cbbb34b110555fc4a52427))
* **fastedge:** remove readOnly name from app_store required fields ([58e03a7](https://github.com/G-Core/terraform-provider-gcore/commit/58e03a7827ca9ca36d8e3ae577f36a47ea5f46fa))
* improve acctest script package handling ([20fda80](https://github.com/G-Core/terraform-provider-gcore/commit/20fda80ea20d8dd3fcfe45a54b61616e1c68f16f))
* list style data sources should always have id value populated ([c8788d1](https://github.com/G-Core/terraform-provider-gcore/commit/c8788d1d6b52b93bbdedf0295c462bb8dac2e18d))
* prefer named identifier field over id alias, missing ImportStates in certain resources ([b7dfae1](https://github.com/G-Core/terraform-provider-gcore/commit/b7dfae1b5b0d13f5a2df90df0c6c625a87b88043))
* **provider:** remove duplicate cdn_origin_group data source registration ([3148739](https://github.com/G-Core/terraform-provider-gcore/commit/3148739a3bbae08233136bc4fec1f9d98bd8b1b8))
* remove task_id, creator_task_id, and tasks fields from schemas ([9005503](https://github.com/G-Core/terraform-provider-gcore/commit/90055032a2d783423429d50753dbe54dea6bbc92))
* replace stale stainless-sdks import paths with G-Core module path ([247bdae](https://github.com/G-Core/terraform-provider-gcore/commit/247bdae97c2f3853dd20be61cf7540cf2fd2ed91))
* resolve compilation errors from tags jsontypes migration ([ebabfac](https://github.com/G-Core/terraform-provider-gcore/commit/ebabfac3f7f98b1e26a335c09c03751d10819d7f))
* resolve configuration drift in load balancer and listener resources ([1aa974c](https://github.com/G-Core/terraform-provider-gcore/commit/1aa974c24afcc04fd295c1f8d3966f3e63304dd2))
* revert tags jsontypes migration fixes ([ebc3bbc](https://github.com/G-Core/terraform-provider-gcore/commit/ebc3bbc373c505845d9aa83695343c4564737c5c))
* **router:** preserve interfaces field after PATCH response unmarshal ([d3cf4be](https://github.com/G-Core/terraform-provider-gcore/commit/d3cf4be84c9cc17aac29e34bc8655143eae2eeda))
* spurious update plans for float attributes after import ([94fc8c9](https://github.com/G-Core/terraform-provider-gcore/commit/94fc8c92dc7e897915aafda72f12c64f06330ee7))
* **terraform:** add missing imports in provider.go ([598012f](https://github.com/G-Core/terraform-provider-gcore/commit/598012f75adf8c6c4976fb40fdcf97f0eca30ee4))
* **terraform:** remove duplicate resource references in provider ([56f8003](https://github.com/G-Core/terraform-provider-gcore/commit/56f80034d46eb544ec52fbca7849f8274b96eb0a))
* **terraform:** remove more duplicate resource references in provider ([e7a3616](https://github.com/G-Core/terraform-provider-gcore/commit/e7a36166753675f9cfd60e821cb056ebb3834bdf))
* **types:** correctly define false enum ([93f927f](https://github.com/G-Core/terraform-provider-gcore/commit/93f927f71399fb77cf12aa2cb089ff54d1c2091d))
* update stale module path imports for next branch ([2c8f2d1](https://github.com/G-Core/terraform-provider-gcore/commit/2c8f2d1f375fe3cf22a7175ee093662888ffcebf))
* update stale module path imports for next branch ([1f78c8c](https://github.com/G-Core/terraform-provider-gcore/commit/1f78c8cf48e6985ce2e2ff2886d018ff3d125a2c))


### Chores

* add .env and .envrc to gitignore ([ef53fdc](https://github.com/G-Core/terraform-provider-gcore/commit/ef53fdc49db41ed6230988007e347a7069ecbfa7))
* bump dependency version ([ac1c8db](https://github.com/G-Core/terraform-provider-gcore/commit/ac1c8db42d757f9bcd4dfdc289b9c45284ab7a9d))
* **cdn:** fix name of gcore_cdn_resource_rule ([bb1db5c](https://github.com/G-Core/terraform-provider-gcore/commit/bb1db5cfbff60dfb129e8eabcfab24c2093f7ac3))
* change naming for POST, PUT, PATCH, DELETE models ([9e5a935](https://github.com/G-Core/terraform-provider-gcore/commit/9e5a93570ec9b060b62a1e446503f699f78b33ac))
* **cloud:** disable terraform for inference deployment ([cea1c33](https://github.com/G-Core/terraform-provider-gcore/commit/cea1c33c5d821b844930b690f5619236663ee0cb))
* **docs:** add missing descriptions ([3390674](https://github.com/G-Core/terraform-provider-gcore/commit/3390674fe1cf93c0aa8c46c1b5654347aec60506))
* **docs:** regenerate docs to sync with current schemas ([#165](https://github.com/G-Core/terraform-provider-gcore/issues/165)) ([46ba2ce](https://github.com/G-Core/terraform-provider-gcore/commit/46ba2cef22f7c578e55e7022c90855dc23203c90))
* ensure tests build as part of lint step ([3cde506](https://github.com/G-Core/terraform-provider-gcore/commit/3cde506433ae0634d2ca6973600ef8a8f092c1f5))
* fix conflicts ([3e705f2](https://github.com/G-Core/terraform-provider-gcore/commit/3e705f29e2a42440d9cb9a4cf57b53bc50572e3f))
* **internal:** codegen related update ([2cf5a3f](https://github.com/G-Core/terraform-provider-gcore/commit/2cf5a3f4065906b910d7d8017a8fc8bc158fe24b))
* **internal:** codegen related update ([bab0f49](https://github.com/G-Core/terraform-provider-gcore/commit/bab0f4935de3acebf9f2ed964e5e016183cff99e))
* **internal:** codegen related update ([804e8e5](https://github.com/G-Core/terraform-provider-gcore/commit/804e8e5a17a3dee3cbf00382029ef195d8bc1565))
* **internal:** codegen related update ([5f67f0a](https://github.com/G-Core/terraform-provider-gcore/commit/5f67f0a40e60b12a11aa60cdd93de46729119e65))
* **internal:** codegen related update ([6310816](https://github.com/G-Core/terraform-provider-gcore/commit/63108163a714088d7c3b32f646f874038a11ea33))
* **internal:** codegen related update ([01f72f1](https://github.com/G-Core/terraform-provider-gcore/commit/01f72f14956e11d8b48f4ed8a69ba13e15348931))
* **internal:** codegen related update ([75cff8d](https://github.com/G-Core/terraform-provider-gcore/commit/75cff8de6d30438012526e104267e3bb942b8a07))
* **internal:** codegen related update ([daac42f](https://github.com/G-Core/terraform-provider-gcore/commit/daac42f8b23472694f5dc06fe01265a219f2a76a))
* **internal:** codegen related update ([93b5016](https://github.com/G-Core/terraform-provider-gcore/commit/93b501654609fc1b84d86930cb0a4cfea1498abb))
* **internal:** codegen related update ([8379f85](https://github.com/G-Core/terraform-provider-gcore/commit/8379f859c08273e9ef1c7b1d0a7f831acf44cfde))
* **internal:** codegen related update ([8fedffd](https://github.com/G-Core/terraform-provider-gcore/commit/8fedffda65cccaca9021355cb458e9a29abe3bbf))
* **internal:** codegen related update ([6f75ef2](https://github.com/G-Core/terraform-provider-gcore/commit/6f75ef286fd44fb154b6a57500391e4f40e45161))
* **internal:** codegen related update ([40cd9c5](https://github.com/G-Core/terraform-provider-gcore/commit/40cd9c53517d289c9cdf3c75b535e66c95ac486e))
* **internal:** codegen related update ([db0877c](https://github.com/G-Core/terraform-provider-gcore/commit/db0877cb812c96b75bc39bb979528c1e884b5720))
* **internal:** codegen related update ([d5373a9](https://github.com/G-Core/terraform-provider-gcore/commit/d5373a9eba8622eae97b6884ae07214b5f40cf24))
* **internal:** codegen related update ([f1068a5](https://github.com/G-Core/terraform-provider-gcore/commit/f1068a508af911107cc6fb7e8e54ba2830d8ef39))
* **internal:** update `actions/checkout` version ([7add8eb](https://github.com/G-Core/terraform-provider-gcore/commit/7add8ebdfa926c0d99add0030627e9c4e78e6d3c))
* **test:** do not count install time for mock server timeout ([c22bbda](https://github.com/G-Core/terraform-provider-gcore/commit/c22bbda93c5668fb48024ea442fa9a54440ae5bc))
* update SDK settings ([6c43c61](https://github.com/G-Core/terraform-provider-gcore/commit/6c43c61caec2fa5260d10aab600d7a7bb9eda878))


### Documentation

* add descriptions to client settings options ([72c85ad](https://github.com/G-Core/terraform-provider-gcore/commit/72c85adf79de7619da54a60f4df4fc13483bc15f))
* add schema-behaviors skill ([92e8e03](https://github.com/G-Core/terraform-provider-gcore/commit/92e8e0383b1150020f2d7ad3c6179fc835a3f981))
* bump minimum Terraform CLI version to 1.11 ([6beba87](https://github.com/G-Core/terraform-provider-gcore/commit/6beba87795af167ff2121ebab23fd14de824f430))
* **cloud:** update cloud_instance and cloud_secret with latest schemas ([7984796](https://github.com/G-Core/terraform-provider-gcore/commit/79847966ab7ff3e5dbe3a4d728b8352b4ed4e86c))
* replace stale stainless-sdks import paths ([44e3d90](https://github.com/G-Core/terraform-provider-gcore/commit/44e3d9041b17f4f11e4a37664f7be3ed802cd0cb))
* streamline text in index.md ([31bb803](https://github.com/G-Core/terraform-provider-gcore/commit/31bb803a2f9f0cdf3ceb42fbcd9fd4a2e2ee3825))


### Refactors

* move generic plan modifiers to shared package ([53fcc2d](https://github.com/G-Core/terraform-provider-gcore/commit/53fcc2df1804b4470c683415f9d4cd41632c24b9))
* remove unnecessary WithJSONSet and clean up comments ([fdccfc6](https://github.com/G-Core/terraform-provider-gcore/commit/fdccfc653f82286251b3cb8f9c8fd7070c0b775f))
* **router:** optimize Update flow with consolidated PATCH and correct API call ordering ([2d221cd](https://github.com/G-Core/terraform-provider-gcore/commit/2d221cd5bab61e6136e7202267d4882b541f33cb))
* **router:** remove unnecessary preservedInterfaces logic ([6bf5261](https://github.com/G-Core/terraform-provider-gcore/commit/6bf5261985326a24f2b66a62899178be9eee35e9))
* **router:** use ([8ea1064](https://github.com/G-Core/terraform-provider-gcore/commit/8ea10645ad44f1b7d6fcbf77f0756adbf02d5a88))
