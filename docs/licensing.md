# Open-Source Licensing
## 1. Licensing Objectives
- Free personal and commercial use.
- Permission to modify and redistribute OpenDesk.
- Retention of copyright and license notices.
- Allowing businesses to provide paid hosting services.
- Corresponding source code disclosure when applicable.
- Preventing the distribution of proprietary derivatives. 

## 2. License Comparison

| License | Commercial Use | Modification | Redistribution | Closed-Source Derivatives | Network Copyleft |
|---|---|---|---|---|---|
| MIT | Yes | Yes | Yes | Yes | No |
| Apache 2.0 | Yes | Yes | Yes | Yes | No |
| BSD 3-Clause | Yes | Yes | Yes | Yes | No | 
| GPL-3.0 | Yes | Yes | Conditional | No | No |
| AGPL-3.0 | Yes | Yes | Conditional | No | Yes |

Permissive licenses also impose conditions, such as retaining copyright and license notices.

GPL and AGPL impose additional copyleft obligations.

Closed-source derivatives refers to the distribution of covered derivative works, rather than private modifications. 

## 3. Selected License

| Property | Value |
|---|---|
| License name | AGPL 3.0 |
| SPDX identifier | AGPL-3.0-or-later |
| License category | Strong copyleft with network copyleft |
| Official license URL | https://www.gnu.org/licenses/agpl-3.0.txt |

## 4. Justification
The AGPL-3.0 license was selected for OpenDesk because it allows free personal and commercial use whilst imposing copyleft obligations that help preserve the open-source nature of the software.

Unlike permissive licenses such as MIT, AGPL-3.0 requires covered derivative works to remain under the applicable open-source licensing terms when distributed.

AGPL-3.0 is more suitable than GPL-3.0 because OpenDesk is a web-based application. If a business modifies OpenDesk and provides access to it over a network, users interacting with the modified software must be offered access to its corresponding source code.

A potential disadvantage of AGPL-3.0 is that businesses may be discouraged from adopting or integrating OpenDesk due to its additional licensing obligations. However, this disadvantage is considered acceptable because maintaining the open-source nature of OpenDesk is a primary project objective.

The AGPL-3.0-or-later identifier was selected to allow recipients to use future versions of the license published by the Free Software Foundation.

## 5. Licensing Obligations
### 5.1 Permissions
- Individuals and businesses may use OpenDesk for personal and commercial purposes.
- Developers may modify the source code.
- Original and modified versions of OpenDesk may be redistributed subject to the license conditions.
- Businesses may charge for distribution, hosting and support services.
- Patent rights are granted as defined by the license.

### 5.2 Conditions
- Existing copyright and license notices must be retained when redistributing the software.
- A copy of the applicable license must accompany redistributed versions.
- Modified versions must contain appropriate notices identifying that changes have been made and their relevant dates. 
- Covered derivative works must be distributed under the applicable AGPL licensing terms.
- Corresponding source code must be made available in accordance with the license's distribution requirements.
- Modified versions that support remote network interaction must prominently offer their corresponding source code to users interacting with them remotely, at no charge.

### 5.3 Limitations
- OpenDesk is provided without warranty to the extent permitted by applicable law.
- The developers and contributors are not liable for damages arising from the use of OpenDesk, subject to applicable law and the terms of the license.

## 6. References
- [Choose a License](https://choosealicense.com)
- [GNU Affero General Public License](https://www.gnu.org/licenses/agpl-3.0.en.html)
- [GNU Licensing FAQ](https://www.gnu.org/licenses/gpl-faq.html)
- [SPDX - AGPL-3.0-or-later](https://spdx.org/licenses/AGPL-3.0-or-later.html)
- [Open Source Definition](https://opensource.org/osd)
